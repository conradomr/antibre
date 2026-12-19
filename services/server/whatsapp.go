package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
)

// startWhatsApp abre a sessão do whatsmeow no Postgres e conecta (ou inicia o
// pareamento por QR).
func (a *App) startWhatsApp(ctx context.Context) error {
	waDB, err := sql.Open("pgx", a.cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("abrir banco do whatsmeow: %w", err)
	}
	container := sqlstore.NewWithDB(waDB, "postgres", waLog.Stdout("Database", "WARN", true))
	// NewWithDB não roda Upgrade sozinho.
	if err := container.Upgrade(ctx); err != nil {
		container.Close()
		return fmt.Errorf("migrar esquema do whatsmeow: %w", err)
	}

	deviceStore, err := container.GetFirstDevice(ctx)
	if err != nil {
		container.Close()
		return fmt.Errorf("carregar dispositivo: %w", err)
	}

	client := whatsmeow.NewClient(deviceStore, waLog.Stdout("Client", "INFO", true))
	client.AddEventHandler(a.handleEvent)

	a.client = client
	a.waContainer = container

	if client.Store.ID != nil {
		log.Printf("sessão encontrada: %s", client.Store.ID)
		if err := client.Connect(); err != nil {
			log.Printf("erro ao conectar com sessão salva: %v", err)
		}
	} else {
		go a.loginLoop()
	}
	return nil
}

// loginLoop mantém o canal de QR aberto até o pareamento concluir.
func (a *App) loginLoop() {
	a.loginMu.Lock()
	defer a.loginMu.Unlock()

	for {
		if a.client.Store.ID != nil {
			return
		}

		qrChan, err := a.client.GetQRChannel(a.ctx)
		if err != nil {
			log.Printf("não foi possível iniciar o QR: %v", err)
			time.Sleep(5 * time.Second)
			continue
		}
		if err := a.client.Connect(); err != nil {
			log.Printf("erro ao conectar para login: %v", err)
			time.Sleep(5 * time.Second)
			continue
		}

		success := false
		for event := range qrChan {
			switch event.Event {
			case whatsmeow.QRChannelEventCode:
				a.setQR(event.Code)
			case "success":
				success = true
				a.qr.publish(qrEvent{Type: "paired"})
				log.Println("login concluído")
			case "timeout":
				a.qr.publish(qrEvent{Type: "timeout"})
				log.Println("QR expirou, gerando um novo...")
			case "error":
				a.qr.publish(qrEvent{Type: "error"})
				log.Printf("erro no pareamento: %v", event.Error)
			}
		}

		a.setQR("")
		if success || a.client.Store.ID != nil {
			return
		}
		time.Sleep(2 * time.Second)
	}
}

func (a *App) setQR(code string) {
	a.qr.setCode(code)
}

func (a *App) currentQR() string {
	return a.qr.current()
}

func (a *App) handleEvent(event any) {
	switch value := event.(type) {
	case *events.Connected:
		a.setQR("")
		log.Println("conectado ao WhatsApp")
	case *events.Disconnected:
		log.Println("desconectado do WhatsApp")
	case *events.LoggedOut:
		log.Println("sessão encerrada no celular")
		a.setQR("")
		go a.loginLoop()
	case *events.Message:
		a.onMessage(value)
	}
}

// onMessage grava a mensagem recebida (ou enviada por outro aparelho) e
// atualiza a conversa.
func (a *App) onMessage(event *events.Message) {
	if event.Message.GetReactionMessage() != nil || event.Message.GetProtocolMessage() != nil || event.IsEdit {
		return
	}

	text := extractText(event.Message)
	if text == "" {
		return
	}

	senderName := event.Info.PushName
	sender := event.Info.Sender.String()
	if event.Info.IsFromMe {
		senderName = "Você"
		sender = ownJID(a.client)
	}

	chatID := event.Info.Chat.String()
	message := Message{
		ID:         event.Info.ID,
		Chat:       chatID,
		Sender:     sender,
		SenderName: senderName,
		FromMe:     event.Info.IsFromMe,
		TS:         event.Info.Timestamp.Unix(),
		Text:       text,
	}
	if err := a.insertMessage(a.ctx, message); err != nil {
		log.Printf("gravar mensagem: %v", err)
		return
	}
	if err := a.upsertChat(a.ctx, chatID, a.chatName(a.ctx, event), text, message.TS); err != nil {
		log.Printf("gravar chat: %v", err)
	}
}

// chatName resolve o nome exibível de um chat: grupo, agenda (nos dois
// sentidos LID <-> número), pushName do contato e, por fim, o telefone.
func (a *App) chatName(ctx context.Context, event *events.Message) string {
	chat := event.Info.Chat.ToNonAD()

	if chat.Server == types.GroupServer {
		if info, err := a.client.GetGroupInfo(ctx, chat); err == nil {
			return info.Name
		}
		return ""
	}

	candidates := []types.JID{chat}
	if chat.Server == types.HiddenUserServer {
		if pn, err := a.client.Store.LIDs.GetPNForLID(ctx, chat); err == nil && !pn.IsEmpty() {
			candidates = append(candidates, pn.ToNonAD())
		}
	} else if chat.Server == types.DefaultUserServer || chat.Server == types.LegacyUserServer {
		if lid, err := a.client.Store.LIDs.GetLIDForPN(ctx, chat); err == nil && !lid.IsEmpty() {
			candidates = append(candidates, lid.ToNonAD())
		}
	}

	if !event.Info.IsFromMe {
		if name := strings.TrimSpace(event.Info.PushName); name != "" {
			return name
		}
	}
	for _, jid := range candidates {
		contact, err := a.client.Store.Contacts.GetContact(ctx, jid)
		if err != nil {
			continue
		}
		for _, name := range []string{contact.FullName, contact.FirstName, contact.PushName, contact.BusinessName} {
			if strings.TrimSpace(name) != "" {
				return name
			}
		}
	}
	for _, jid := range candidates {
		if jid.Server == types.DefaultUserServer || jid.Server == types.LegacyUserServer {
			return jid.User
		}
	}
	return ""
}

func ownJID(client *whatsmeow.Client) string {
	if client.Store.ID == nil {
		return ""
	}
	return client.Store.ID.String()
}

// extractText devolve o conteúdo exibível de uma mensagem.
func extractText(message *waE2E.Message) string {
	if message == nil {
		return ""
	}
	if text := message.GetConversation(); text != "" {
		return text
	}
	if extended := message.GetExtendedTextMessage(); extended != nil && extended.GetText() != "" {
		return extended.GetText()
	}
	if image := message.GetImageMessage(); image != nil {
		return strings.TrimSpace("[imagem] " + image.GetCaption())
	}
	if video := message.GetVideoMessage(); video != nil {
		return strings.TrimSpace("[vídeo] " + video.GetCaption())
	}
	if message.GetAudioMessage() != nil {
		return "[áudio]"
	}
	if document := message.GetDocumentMessage(); document != nil {
		return strings.TrimSpace("[documento] " + document.GetFileName())
	}
	if message.GetStickerMessage() != nil {
		return "[figurinha]"
	}
	if location := message.GetLocationMessage(); location != nil {
		return fmt.Sprintf("[localização] %.5f, %.5f", location.GetDegreesLatitude(), location.GetDegreesLongitude())
	}
	if contact := message.GetContactMessage(); contact != nil {
		return strings.TrimSpace("[contato] " + contact.GetDisplayName())
	}
	return ""
}
