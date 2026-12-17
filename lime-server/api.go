package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/skip2/go-qrcode"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
)

const (
	maxChats          = 500
	defaultMsgLimit   = 200
	maxMessageLimit   = 500
	maxSendBody       = 64 << 10
)

func (a *App) router() http.Handler {
	mux := http.NewServeMux()

	// autenticação (abertas)
	mux.HandleFunc("GET /api/me", a.handleMe)
	mux.HandleFunc("POST /api/setup", a.handleSetup)
	mux.HandleFunc("POST /api/login", a.handleLogin)
	mux.HandleFunc("POST /api/logout", a.handleLogout)

	// área autenticada
	mux.HandleFunc("GET /api/users", a.requireAuth(a.handleUsersList))
	mux.HandleFunc("POST /api/users", a.requireAuth(a.handleUsersCreate))
	mux.HandleFunc("DELETE /api/users", a.requireAuth(a.handleUsersDelete))
	mux.HandleFunc("GET /api/status", a.requireAuth(a.handleStatus))
	mux.HandleFunc("GET /api/qr.png", a.requireAuth(a.handleQR))
	mux.HandleFunc("POST /api/whatsapp/logout", a.requireAuth(a.handleWhatsAppLogout))
	mux.HandleFunc("GET /api/chats", a.requireAuth(a.handleChats))
	mux.HandleFunc("GET /api/messages", a.requireAuth(a.handleMessages))
	mux.HandleFunc("POST /api/send", a.requireAuth(a.handleSend))
	mux.HandleFunc("GET /api/avatar", a.requireAuth(a.handleAvatar))
	mux.HandleFunc("GET /api/clients", a.requireAuth(a.handleClientsList))
	mux.HandleFunc("GET /api/clients/filters", a.requireAuth(a.handleClientFilters))
	mux.HandleFunc("GET /api/clients/{id}/profile", a.requireAuth(a.handleClientProfile))

	// páginas
	mux.HandleFunc("GET /admin", a.handleAdmin)
	mux.Handle("/", http.FileServer(http.Dir(webDir())))
	return noStore(mux)
}

// noStore evita que o navegador guarde HTML/JS/CSS antigos.
func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("responder JSON: %v", err)
	}
}

func serverError(w http.ResponseWriter, err error) {
	log.Printf("erro na API: %v", err)
	http.Error(w, "erro interno", http.StatusInternalServerError)
}

func (a *App) handleStatus(w http.ResponseWriter, _ *http.Request) {
	// IsLoggedIn (e não IsConnected): durante o pareamento o socket já está
	// conectado, mas ainda não há sessão de dispositivo pareada.
	writeJSON(w, http.StatusOK, map[string]any{
		"connected": a.client.IsLoggedIn(),
		"qr":        a.currentQR(),
	})
}

func (a *App) handleQR(w http.ResponseWriter, _ *http.Request) {
	code := a.currentQR()
	if code == "" {
		http.Error(w, "sem QR disponível", http.StatusNotFound)
		return
	}
	png, err := qrcode.Encode(code, qrcode.Medium, 320)
	if err != nil {
		serverError(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	_, _ = w.Write(png)
}

func (a *App) handleChats(w http.ResponseWriter, r *http.Request) {
	chats, err := a.listChats(r.Context(), maxChats)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, chats)
}

func (a *App) handleMessages(w http.ResponseWriter, r *http.Request) {
	chatID := r.URL.Query().Get("chat")
	if chatID == "" {
		http.Error(w, "parâmetro chat é obrigatório", http.StatusBadRequest)
		return
	}
	limit := defaultMsgLimit
	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > maxMessageLimit {
			http.Error(w, "limit inválido", http.StatusBadRequest)
			return
		}
		limit = parsed
	}
	messages, err := a.listMessages(r.Context(), chatID, limit)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, messages)
}

func (a *App) handleSend(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Chat string `json:"chat"`
		Text string `json:"text"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxSendBody))
	if err := decoder.Decode(&request); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	request.Text = strings.TrimSpace(request.Text)
	if request.Chat == "" || request.Text == "" {
		http.Error(w, "chat e text são obrigatórios", http.StatusBadRequest)
		return
	}
	if !a.client.IsConnected() {
		http.Error(w, "WhatsApp desconectado", http.StatusServiceUnavailable)
		return
	}
	jid, err := parseChatJID(request.Chat)
	if err != nil {
		http.Error(w, "chat inválido", http.StatusBadRequest)
		return
	}

	text := request.Text
	outgoing := &waE2E.Message{Conversation: &text}
	response, err := a.client.SendMessage(r.Context(), jid, outgoing)
	if err != nil {
		log.Printf("enviar mensagem: %v", err)
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	ts := response.Timestamp.Unix()
	if ts <= 0 {
		ts = time.Now().Unix()
	}
	id := string(response.ID)
	if id == "" {
		id = fmt.Sprintf("local-%d", time.Now().UnixNano())
	}
	message := Message{
		ID:         id,
		Chat:       request.Chat,
		Sender:     ownJID(a.client),
		SenderName: "Você",
		FromMe:     true,
		TS:         ts,
		Text:       request.Text,
	}
	if err := a.insertMessage(r.Context(), message); err != nil {
		log.Printf("gravar mensagem enviada: %v", err)
	}
	if err := a.upsertChat(r.Context(), request.Chat, "", request.Text, ts); err != nil {
		log.Printf("atualizar chat: %v", err)
	}
	writeJSON(w, http.StatusOK, message)
}

func (a *App) handleAvatar(w http.ResponseWriter, r *http.Request) {
	chatID := r.URL.Query().Get("chat")
	if chatID == "" {
		http.Error(w, "parâmetro chat é obrigatório", http.StatusBadRequest)
		return
	}
	jid, err := parseChatJID(chatID)
	if err != nil {
		http.Error(w, "chat inválido", http.StatusBadRequest)
		return
	}
	image, err := a.avatarFor(r.Context(), jid)
	if err != nil {
		serverError(w, err)
		return
	}
	if image == nil || len(image.Data) == 0 {
		http.Error(w, "sem foto de perfil", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", image.ContentType)
	_, _ = w.Write(image.Data)
}

// handleWhatsAppLogout desparea o aparelho; o loginLoop volta a gerar QR
// para um novo pareamento.
func (a *App) handleWhatsAppLogout(w http.ResponseWriter, r *http.Request) {
	a.setQR("")
	if a.client.IsLoggedIn() {
		if err := a.client.Logout(r.Context()); err != nil {
			log.Printf("desconectar WhatsApp: %v", err)
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
	}
	go a.loginLoop()
	writeJSON(w, http.StatusOK, map[string]any{"connected": false})
}

// parseChatJID recusa JIDs sem servidor ou de servidores desconhecidos.
func parseChatJID(raw string) (types.JID, error) {
	jid, err := types.ParseJID(raw)
	if err != nil {
		return jid, err
	}
	if jid.User == "" || jid.Server == "" {
		return jid, fmt.Errorf("JID incompleto")
	}
	switch jid.Server {
	case types.DefaultUserServer, types.LegacyUserServer, types.GroupServer,
		types.HiddenUserServer, types.NewsletterServer, types.BroadcastServer:
		return jid, nil
	default:
		return jid, fmt.Errorf("servidor de JID não suportado: %s", jid.Server)
	}
}
