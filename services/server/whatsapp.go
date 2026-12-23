package main

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log"
	"net/http"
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
	go a.avatarLoop()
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
		a.qr.publish(qrEvent{Type: "connected"})
		log.Println("conectado ao WhatsApp")
		go a.backfillAvatars()
	case *events.Disconnected:
		a.qr.publish(qrEvent{Type: "disconnected"})
		log.Println("desconectado do WhatsApp")
	case *events.LoggedOut:
		log.Println("sessão encerrada no celular")
		a.setQR("")
		a.qr.publish(qrEvent{Type: "disconnected"})
		go a.loginLoop()
	case *events.Message:
		a.onMessage(value)
	case *events.Receipt:
		a.onReceipt(value)
	}
}

// mediaItem descreve a mídia de uma mensagem.
type mediaItem struct {
	kind         string
	mime         string
	fileName     string
	limit        int
	caption      string
	downloadable whatsmeow.DownloadableMessage
}

// mediaFromMessage extrai a mídia de uma mensagem (imagem, figurinha, vídeo ou gif).
func mediaFromMessage(message *waE2E.Message) *mediaItem {
	if image := message.GetImageMessage(); image != nil {
		return &mediaItem{kind: "image", mime: image.GetMimetype(), limit: maxMediaBytes,
			caption: strings.TrimSpace(image.GetCaption()), downloadable: image}
	}
	if sticker := message.GetStickerMessage(); sticker != nil {
		return &mediaItem{kind: "sticker", mime: sticker.GetMimetype(), limit: maxMediaBytes,
			downloadable: sticker}
	}
	if video := message.GetVideoMessage(); video != nil {
		kind := "video"
		if video.GetGifPlayback() {
			kind = "gif"
		}
		return &mediaItem{kind: kind, mime: video.GetMimetype(), limit: maxVideoBytes,
			caption: strings.TrimSpace(video.GetCaption()), downloadable: video}
	}
	if document := message.GetDocumentMessage(); document != nil {
		mime := document.GetMimetype()
		kind := "document"
		if strings.HasPrefix(mime, "image/gif") {
			kind = "gif"
		}
		return &mediaItem{kind: kind, mime: mime, limit: maxVideoBytes,
			caption: strings.TrimSpace(document.GetCaption()),
			fileName: document.GetFileName(), downloadable: document}
	}
	if audio := message.GetAudioMessage(); audio != nil {
		return &mediaItem{kind: "audio", mime: audio.GetMimetype(), limit: maxAudioBytes,
			downloadable: audio}
	}
	return nil
}

// editInfo devolve o id da mensagem editada e o novo texto, quando o evento
// é uma edição (do bot ou de um usuário).
func editInfo(event *events.Message) (targetID, text string) {
	if protocol := event.Message.GetProtocolMessage(); protocol != nil {
		if edited := protocol.GetEditedMessage(); edited != nil {
			return protocol.GetKey().GetID(), extractText(edited)
		}
		return "", ""
	}
	if event.IsEdit {
		return event.Info.MsgBotInfo.EditTargetID, extractText(event.Message)
	}
	return "", ""
}

// onMessage grava a mensagem recebida (ou enviada por outro aparelho) e
// atualiza a conversa.
func (a *App) onMessage(event *events.Message) {
	// status do WhatsApp não é conversa: não grava
	if event.Info.Chat == types.StatusBroadcastJID {
		return
	}
	if reaction := event.Message.GetReactionMessage(); reaction != nil {
		a.onReaction(event, reaction)
		return
	}
	if targetID, newText := editInfo(event); targetID != "" && newText != "" {
		if err := a.updateMessageText(a.ctx, targetID, newText); err != nil {
			log.Printf("editar mensagem %s: %v", targetID, err)
		}
		return
	}
	if event.Message.GetProtocolMessage() != nil {
		return
	}

	media := mediaFromMessage(event.Message)
	text := extractText(event.Message)
	if media != nil {
		text = media.caption
	}
	if text == "" && media == nil {
		return
	}
	if mentions := a.mentionNames(a.ctx, event.Message); len(mentions) > 0 {
		text = replaceMentions(text, mentions)
	}

	senderName := event.Info.PushName
	sender := event.Info.Sender.String()
	if event.Info.IsFromMe {
		senderName = "Você"
		sender = ownJID(a.client)
	}

	chatID := event.Info.Chat.String()
	status := ""
	if event.Info.IsFromMe {
		status = "sent"
	}
	message := Message{
		ID:         event.Info.ID,
		Chat:       chatID,
		Sender:     sender,
		SenderName: senderName,
		FromMe:     event.Info.IsFromMe,
		TS:         event.Info.Timestamp.Unix(),
		Text:       text,
		Status:     status,
	}
	if contextInfo := messageContextInfo(event.Message); contextInfo != nil && contextInfo.GetStanzaID() != "" {
		message.ReplyTo = contextInfo.GetStanzaID()
		message.ReplyAuthor, message.ReplyPreview = a.replyMeta(a.ctx, message.ReplyTo, contextInfo)
	}
	if err := a.insertMessage(a.ctx, message); err != nil {
		log.Printf("gravar mensagem: %v", err)
		return
	}
	preview := text
	if preview == "" {
		switch media.kind {
		case "sticker":
			preview = "[figurinha]"
		case "gif":
			preview = "[gif]"
		case "video":
			preview = "[vídeo]"
		case "audio":
			preview = "[áudio]"
		default:
			preview = "[imagem]"
		}
	}
	if err := a.upsertChat(a.ctx, chatID, a.chatName(a.ctx, event), preview, message.TS); err != nil {
		log.Printf("gravar chat: %v", err)
	}
	// enviada -> Meus; recebida -> reabre o concluído para a Entrada
	if event.Info.IsFromMe {
		a.assignMineOnSend(a.ctx, chatID)
	} else {
		a.reopenChatOnIncoming(a.ctx, chatID)
	}
	go a.ensureAvatar(chatID)
	if media != nil {
		go a.storeMedia(message.ID, media)
	}
}

// onReceipt atualiza o status das mensagens enviadas (enviada/entregue/lida).
func (a *App) onReceipt(receipt *events.Receipt) {
	if receipt.IsFromMe {
		return
	}
	status := ""
	switch receipt.Type {
	case types.ReceiptTypeDelivered:
		status = "delivered"
	case types.ReceiptTypeRead, types.ReceiptTypePlayed:
		status = "read"
	case types.ReceiptTypeSender:
		status = "sent"
	default:
		return
	}
	for _, id := range receipt.MessageIDs {
		if err := a.updateMessageStatus(a.ctx, string(id), status); err != nil {
			log.Printf("atualizar status de %s: %v", id, err)
		}
	}
}

// onReaction grava a reação recebida (ou enviada por outro aparelho).
func (a *App) onReaction(event *events.Message, reaction *waE2E.ReactionMessage) {
	target := reaction.GetKey().GetID()
	if target == "" {
		return
	}
	sender := event.Info.Sender.String()
	if event.Info.IsFromMe {
		sender = ownJID(a.client)
	}
	if err := a.upsertReaction(a.ctx, target, sender, reaction.GetText()); err != nil {
		log.Printf("gravar reação de %s: %v", target, err)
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

const maxAvatarBytes = 1 << 20 // 1 MB

const maxMediaBytes = 16 << 20 // 16 MB

const maxVideoBytes = 64 << 20 // 64 MB

const maxAudioBytes = 32 << 20 // 32 MB

var avatarHTTP = &http.Client{Timeout: 20 * time.Second}

// storeMedia baixa a mídia da mensagem e guarda no banco.
func (a *App) storeMedia(messageID string, media *mediaItem) {
	if media == nil || media.downloadable == nil {
		return
	}

	ctx := a.ctx
	data, err := a.client.Download(ctx, media.downloadable)
	if err != nil {
		log.Printf("baixar mídia %s: %v", messageID, err)
		return
	}
	if len(data) == 0 || len(data) > media.limit {
		return
	}
	mime := media.mime
	if !mediaAllowed(media.kind, mime) {
		mime = http.DetectContentType(data)
	}
	if !mediaAllowed(media.kind, mime) {
		return
	}
	if err := a.setMedia(ctx, messageID, media.kind, mime, media.fileName, data); err != nil {
		log.Printf("gravar mídia %s: %v", messageID, err)
	}
}

// mediaAllowed valida o mimetype conforme o tipo de mídia.
func mediaAllowed(kind, mime string) bool {
	switch kind {
	case "video":
		return strings.HasPrefix(mime, "video/")
	case "audio":
		return strings.HasPrefix(mime, "audio/")
	case "gif":
		return strings.HasPrefix(mime, "video/") || mime == "image/gif"
	case "document":
		return mime != ""
	default:
		return strings.HasPrefix(mime, "image/")
	}
}

// avatarLoop reabastece fotos de perfil vencidas de tempos em tempos.
func (a *App) avatarLoop() {
	for {
		a.backfillAvatars()
		select {
		case <-a.ctx.Done():
			return
		case <-time.After(10 * time.Minute):
		}
	}
}

// backfillAvatars busca, devagar, as fotos que faltam ou venceram.
func (a *App) backfillAvatars() {
	if a.client == nil || !a.client.IsLoggedIn() {
		return
	}
	chats, err := a.chatsForAvatar(a.ctx, 100)
	if err != nil {
		log.Printf("listar chats para fotos: %v", err)
		return
	}
	for _, id := range chats {
		select {
		case <-a.ctx.Done():
			return
		case <-time.After(time.Second):
		}
		a.ensureAvatar(id)
	}
}

// ensureAvatar busca e guarda a foto de perfil do chat, quando vencida.
func (a *App) ensureAvatar(chatID string) {
	if a.client == nil || !a.client.IsConnected() {
		return
	}

	a.avatarMu.Lock()
	if a.avatarFetch == nil {
		a.avatarFetch = make(map[string]struct{})
	}
	if _, busy := a.avatarFetch[chatID]; busy {
		a.avatarMu.Unlock()
		return
	}
	a.avatarFetch[chatID] = struct{}{}
	a.avatarMu.Unlock()
	defer func() {
		a.avatarMu.Lock()
		delete(a.avatarFetch, chatID)
		a.avatarMu.Unlock()
	}()

	ctx := a.ctx
	if !a.avatarDue(ctx, chatID) {
		return
	}

	chatJID, err := types.ParseJID(chatID)
	if err != nil {
		return
	}

	for _, jid := range a.avatarJIDs(ctx, chatJID) {
		info, err := a.client.GetProfilePictureInfo(ctx, jid,
			&whatsmeow.GetProfilePictureParams{Preview: false})
		if err != nil || info == nil || info.URL == "" {
			continue
		}

		resp, err := avatarHTTP.Get(info.URL)
		if err != nil {
			continue
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, maxAvatarBytes))
		resp.Body.Close()
		if err != nil || resp.StatusCode != http.StatusOK || len(data) == 0 {
			continue
		}

		mime := resp.Header.Get("Content-Type")
		if !strings.HasPrefix(mime, "image/") {
			mime = http.DetectContentType(data)
		}
		if !strings.HasPrefix(mime, "image/") {
			continue
		}

		if err := a.setChatAvatar(ctx, chatID, mime, data); err != nil {
			log.Printf("gravar foto de %s: %v", chatID, err)
		} else {
			log.Printf("foto de perfil atualizada: %s", chatID)
		}
		return
	}
	a.markAvatarAttempt(ctx, chatID)
}

// avatarJIDs devolve os JIDs pelos quais vale procurar a foto (LID <-> número).
func (a *App) avatarJIDs(ctx context.Context, chat types.JID) []types.JID {
	chat = chat.ToNonAD()
	jids := []types.JID{chat}
	switch chat.Server {
	case types.HiddenUserServer:
		if pn, err := a.client.Store.LIDs.GetPNForLID(ctx, chat); err == nil && !pn.IsEmpty() {
			jids = append(jids, pn.ToNonAD())
		}
	case types.DefaultUserServer, types.LegacyUserServer:
		if lid, err := a.client.Store.LIDs.GetLIDForPN(ctx, chat); err == nil && !lid.IsEmpty() {
			jids = append(jids, lid.ToNonAD())
		}
	}
	return jids
}

// messageContextInfo devolve o ContextInfo da mensagem, se houver.
func messageContextInfo(message *waE2E.Message) *waE2E.ContextInfo {
	if extended := message.GetExtendedTextMessage(); extended != nil {
		return extended.GetContextInfo()
	}
	if image := message.GetImageMessage(); image != nil {
		return image.GetContextInfo()
	}
	if video := message.GetVideoMessage(); video != nil {
		return video.GetContextInfo()
	}
	if document := message.GetDocumentMessage(); document != nil {
		return document.GetContextInfo()
	}
	return nil
}

// mentionNames resolve os JIDs mencionados (@) para nomes exibíveis.
func (a *App) mentionNames(ctx context.Context, message *waE2E.Message) map[string]string {
	contextInfo := messageContextInfo(message)
	if contextInfo == nil || len(contextInfo.GetMentionedJID()) == 0 {
		return nil
	}

	names := make(map[string]string)
	for _, raw := range contextInfo.GetMentionedJID() {
		jid, err := types.ParseJID(raw)
		if err != nil {
			continue
		}
		candidates := a.avatarJIDs(ctx, jid.ToNonAD())
		name := ""
		for _, candidate := range candidates {
			contact, err := a.client.Store.Contacts.GetContact(ctx, candidate)
			if err != nil {
				continue
			}
			for _, field := range []string{contact.FullName, contact.FirstName, contact.PushName, contact.BusinessName} {
				if strings.TrimSpace(field) != "" {
					name = field
					break
				}
			}
			if name != "" {
				break
			}
		}
		for _, candidate := range candidates {
			if name != "" {
				names[candidate.User] = name
			}
		}
		if name == "" {
			names[jid.User] = jid.User
		}
	}
	return names
}

// replaceMentions troca "@<número>" pelos nomes resolvidos.
func replaceMentions(text string, mentions map[string]string) string {
	for user, name := range mentions {
		if name == "" || name == user {
			continue
		}
		text = strings.ReplaceAll(text, "@"+user, "@"+name)
	}
	return text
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

// replyMeta descreve a mensagem citada: autor e trecho do texto.
func (a *App) replyMeta(ctx context.Context, id string, contextInfo *waE2E.ContextInfo) (author, preview string) {
	var senderName, text string
	err := a.db.QueryRowContext(ctx,
		`SELECT sender_name, text FROM messages WHERE id = $1`, id).Scan(&senderName, &text)
	if err == nil {
		if strings.TrimSpace(text) == "" {
			text = "[mídia]"
		}
		return senderName, truncate(text, 120)
	}

	if quoted := contextInfo.GetQuotedMessage(); quoted != nil {
		preview = extractText(quoted)
	}
	if jid, err := types.ParseJID(contextInfo.GetParticipant()); err == nil {
		if a.client != nil && a.client.Store.ID != nil && jid.User == a.client.Store.ID.User {
			author = "Você"
		} else {
			author = jid.User
		}
	}
	return author, truncate(preview, 120)
}

// truncate achata espaços e corta o texto no limite de caracteres.
func truncate(text string, limit int) string {
	runes := []rune(strings.Join(strings.Fields(text), " "))
	if len(runes) <= limit {
		return string(runes)
	}
	return string(runes[:limit]) + "…"
}
