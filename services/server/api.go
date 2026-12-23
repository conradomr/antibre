package main

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
)

const (
	maxChats        = 500
	defaultMsgLimit = 200
	maxMessageLimit = 500
	maxSendBody     = 64 << 10
	maxUploadBytes  = 64 << 20 // 64 MB por arquivo enviado
	maxProfileBody  = 2 << 20  // 2 MB (foto do perfil em base64)
	maxProfilePhoto = 1 << 20  // 1 MB depois de decodificada
)

func (a *App) router() http.Handler {
	mux := http.NewServeMux()

	// abertas
	mux.HandleFunc("GET /api/health", a.handleHealth)
	mux.HandleFunc("GET /api/me", a.handleMe)
	mux.HandleFunc("POST /api/setup", a.handleSetup)
	mux.HandleFunc("POST /api/login", a.handleLogin)
	mux.HandleFunc("POST /api/logout", a.handleLogout)

	// área autenticada
	mux.HandleFunc("GET /api/users", a.requireAuth(a.handleUsersList))
	mux.HandleFunc("POST /api/users", a.requireAuth(a.handleUsersCreate))
	mux.HandleFunc("DELETE /api/users", a.requireAuth(a.handleUsersDelete))
	mux.HandleFunc("GET /api/status", a.requireAuth(a.handleStatus))
	mux.HandleFunc("GET /api/profile", a.requireAuth(a.handleProfile))
	mux.HandleFunc("POST /api/profile", a.requireAuth(a.handleProfile))
	mux.HandleFunc("GET /api/profile/avatar", a.requireAuth(a.handleProfileAvatar))
	mux.HandleFunc("GET /api/whatsapp/qr", a.requireAuth(a.handleWhatsAppQR))
	mux.HandleFunc("POST /api/whatsapp/logout", a.requireAuth(a.handleWhatsAppLogout))
	mux.HandleFunc("GET /api/chats", a.requireAuth(a.handleChats))
	mux.HandleFunc("GET /api/lists", a.requireAuth(a.handleLists))
	mux.HandleFunc("POST /api/lists", a.requireAuth(a.handleLists))
	mux.HandleFunc("PATCH /api/lists", a.requireAuth(a.handleLists))
	mux.HandleFunc("DELETE /api/lists", a.requireAuth(a.handleLists))
	mux.HandleFunc("POST /api/lists/assign", a.requireAuth(a.handleListAssign))
	mux.HandleFunc("POST /api/label", a.requireAuth(a.handleLabel))
	mux.HandleFunc("DELETE /api/label", a.requireAuth(a.handleLabel))
	mux.HandleFunc("GET /api/avatar", a.requireAuth(a.handleAvatar))
	mux.HandleFunc("GET /api/media", a.requireAuth(a.handleMedia))
	mux.HandleFunc("GET /api/messages", a.requireAuth(a.handleMessages))
	mux.HandleFunc("POST /api/send", a.requireAuth(a.handleSend))
	mux.HandleFunc("POST /api/send-media", a.requireAuth(a.handleSendMedia))
	mux.HandleFunc("POST /api/react", a.requireAuth(a.handleReact))
	mux.HandleFunc("POST /api/done", a.requireAuth(a.handleDone))
	mux.HandleFunc("POST /api/archive", a.requireAuth(a.handleArchive))

	// frontend compilado, se existir
	if _, err := os.Stat(a.cfg.WebDir); err == nil {
		mux.Handle("/", http.FileServer(http.Dir(a.cfg.WebDir)))
	}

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

// handleHealth é o único endpoint público que fala com o banco.
func (a *App) handleHealth(w http.ResponseWriter, r *http.Request) {
	response := map[string]any{"ok": true, "whatsapp": a.client.IsConnected()}
	status := http.StatusOK
	if err := a.db.PingContext(r.Context()); err != nil {
		response["ok"] = false
		response["database"] = err.Error()
		status = http.StatusServiceUnavailable
	}
	writeJSON(w, status, response)
}

func (a *App) handleStatus(w http.ResponseWriter, _ *http.Request) {
	// IsLoggedIn (e não IsConnected): durante o pareamento o socket já está
	// conectado, mas ainda não há sessão de dispositivo pareada.
	writeJSON(w, http.StatusOK, map[string]any{
		"connected": a.client.IsLoggedIn(),
		"qr":        a.currentQR(),
	})
}

// handleWhatsAppQR transmite o estado do pareamento por SSE; quem desenha o
// QR é o messenger.
func (a *App) handleWhatsAppQR(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming não suportado", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	events, unsubscribe := a.qr.subscribe()
	defer unsubscribe()

	controller := http.NewResponseController(w)
	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()

	send := func(event qrEvent) bool {
		payload, err := json.Marshal(event)
		if err != nil {
			return false
		}
		_ = controller.SetWriteDeadline(time.Now().Add(30 * time.Second))
		if _, err := fmt.Fprintf(w, "data: %s\n\n", payload); err != nil {
			return false
		}
		flusher.Flush()
		return true
	}

	for {
		select {
		case <-r.Context().Done():
			return
		case event := <-events:
			if !send(event) {
				return
			}
		case <-heartbeat.C:
			_ = controller.SetWriteDeadline(time.Now().Add(30 * time.Second))
			if _, err := fmt.Fprint(w, ": heartbeat\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

func (a *App) handleChats(w http.ResponseWriter, r *http.Request) {
	chats, err := a.listChats(r.Context(), maxChats)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, chats)
}

// handleLists gerencia as listas de conversas (GET/POST/PATCH/DELETE).
func (a *App) handleLists(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		lists, err := a.listChatLists(r.Context())
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, lists)

	case http.MethodPost:
		var request struct {
			Name string `json:"name"`
		}
		if !decodeJSON(w, r, &request) {
			return
		}
		name := strings.TrimSpace(request.Name)
		if name == "" || len(name) > 24 {
			http.Error(w, "nome da lista é obrigatório (máx. 24 caracteres)", http.StatusBadRequest)
			return
		}
		list, err := a.createChatList(r.Context(), name)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, list)

	case http.MethodPatch:
		var request struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		}
		if !decodeJSON(w, r, &request) {
			return
		}
		name := strings.TrimSpace(request.Name)
		if request.ID <= 0 || name == "" || len(name) > 24 {
			http.Error(w, "id e nome são obrigatórios (nome até 24 caracteres)", http.StatusBadRequest)
			return
		}
		found, err := a.renameChatList(r.Context(), request.ID, name)
		if err != nil {
			serverError(w, err)
			return
		}
		if !found {
			http.Error(w, "lista não encontrada", http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})

	case http.MethodDelete:
		id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
		if err != nil || id <= 0 {
			http.Error(w, "id inválido", http.StatusBadRequest)
			return
		}
		found, err := a.deleteChatList(r.Context(), id)
		if err != nil {
			serverError(w, err)
			return
		}
		if !found {
			http.Error(w, "lista não encontrada", http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}
}

// handleListAssign põe (ou tira) uma conversa de uma lista.
func (a *App) handleListAssign(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Chat   string `json:"chat"`
		ListID int64  `json:"listId"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	if strings.TrimSpace(request.Chat) == "" || request.ListID < 0 {
		http.Error(w, "chat é obrigatório e listId deve ser >= 0", http.StatusBadRequest)
		return
	}
	found, err := a.assignChatList(r.Context(), request.Chat, request.ListID)
	if err != nil {
		serverError(w, err)
		return
	}
	if !found {
		http.Error(w, "conversa não encontrada", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// handleLabel cria ou remove etiquetas de uma conversa.
func (a *App) handleLabel(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodDelete {
		id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
		if err != nil || id <= 0 {
			http.Error(w, "id inválido", http.StatusBadRequest)
			return
		}
		found, err := a.deleteChatLabel(r.Context(), id)
		if err != nil {
			serverError(w, err)
			return
		}
		if !found {
			http.Error(w, "etiqueta não encontrada", http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		return
	}

	var request struct {
		Chat  string `json:"chat"`
		Label string `json:"label"`
		Color string `json:"color"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	request.Chat = strings.TrimSpace(request.Chat)
	request.Label = strings.TrimSpace(request.Label)
	request.Color = strings.TrimSpace(request.Color)
	if request.Chat == "" || request.Label == "" {
		http.Error(w, "chat e label são obrigatórios", http.StatusBadRequest)
		return
	}
	if len(request.Label) > 32 {
		http.Error(w, "etiqueta longa demais (máx. 32 caracteres)", http.StatusBadRequest)
		return
	}
	if request.Color == "" {
		request.Color = "#475b96"
	}
	if !hexColor.MatchString(request.Color) {
		http.Error(w, "cor inválida (use #rrggbb)", http.StatusBadRequest)
		return
	}
	id, err := a.addChatLabel(r.Context(), request.Chat, request.Label, request.Color)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// handleAvatar entrega a foto de perfil guardada do chat.
func (a *App) handleAvatar(w http.ResponseWriter, r *http.Request) {
	chatID := r.URL.Query().Get("chat")
	if chatID == "" {
		http.Error(w, "parâmetro chat é obrigatório", http.StatusBadRequest)
		return
	}
	mime, data, err := a.chatAvatar(r.Context(), chatID)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	if mime == "" {
		mime = "image/jpeg"
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Cache-Control", "private, max-age=3600")
	_, _ = w.Write(data)
}

// handleProfile lê ou atualiza os dados do usuário logado.
func (a *App) handleProfile(w http.ResponseWriter, r *http.Request) {
	user, _ := a.sessionUser(r)

	if r.Method == http.MethodGet {
		profile, err := a.getUserProfile(r.Context(), user)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, profile)
		return
	}

	var request struct {
		Name        string `json:"name"`
		Nickname    string `json:"nickname"`
		Photo       string `json:"photo"` // data URL opcional
		RemovePhoto bool   `json:"removePhoto"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxProfileBody))
	if err := decoder.Decode(&request); err != nil {
		http.Error(w, "JSON inválido ou grande demais", http.StatusBadRequest)
		return
	}
	request.Name = strings.TrimSpace(request.Name)
	request.Nickname = strings.TrimSpace(request.Nickname)
	if request.Name == "" || len(request.Name) > 40 {
		http.Error(w, "nome é obrigatório (máx. 40 caracteres)", http.StatusBadRequest)
		return
	}
	if len(request.Nickname) > 32 {
		http.Error(w, "apelido longo demais (máx. 32 caracteres)", http.StatusBadRequest)
		return
	}

	if request.Photo != "" {
		mime, data, err := decodeDataURL(request.Photo)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := a.setUserAvatar(r.Context(), user, mime, data); err != nil {
			serverError(w, err)
			return
		}
	} else if request.RemovePhoto {
		if err := a.setUserAvatar(r.Context(), user, "", nil); err != nil {
			serverError(w, err)
			return
		}
	}

	if err := a.updateUserProfile(r.Context(), user, request.Name, request.Nickname); err != nil {
		serverError(w, err)
		return
	}
	profile, err := a.getUserProfile(r.Context(), user)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, profile)
}

// decodeDataURL aceita "data:image/...;base64,..." até o limite da foto.
func decodeDataURL(raw string) (string, []byte, error) {
	if !strings.HasPrefix(raw, "data:") {
		return "", nil, fmt.Errorf("foto inválida")
	}
	comma := strings.Index(raw, ",")
	if comma < 0 {
		return "", nil, fmt.Errorf("foto inválida")
	}
	header := raw[len("data:"):comma]
	if !strings.HasSuffix(header, ";base64") {
		return "", nil, fmt.Errorf("foto precisa ser base64")
	}
	mime := strings.TrimSuffix(header, ";base64")
	if !strings.HasPrefix(mime, "image/") {
		return "", nil, fmt.Errorf("foto precisa ser uma imagem")
	}
	data, err := base64.StdEncoding.DecodeString(raw[comma+1:])
	if err != nil {
		return "", nil, fmt.Errorf("foto inválida")
	}
	if len(data) == 0 || len(data) > maxProfilePhoto {
		return "", nil, fmt.Errorf("foto deve ter até 1 MB")
	}
	return mime, data, nil
}

// handleProfileAvatar entrega a foto do usuário logado.
func (a *App) handleProfileAvatar(w http.ResponseWriter, r *http.Request) {
	user, _ := a.sessionUser(r)
	mime, data, err := a.getUserAvatar(r.Context(), user)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	if mime == "" {
		mime = "image/jpeg"
	}
	w.Header().Set("Content-Type", mime)
	_, _ = w.Write(data)
}

// handleMedia entrega a mídia (imagem) guardada de uma mensagem.
func (a *App) handleMedia(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "parâmetro id é obrigatório", http.StatusBadRequest)
		return
	}
	mime, data, err := a.getMedia(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	if mime == "" {
		mime = "application/octet-stream"
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Cache-Control", "private, max-age=86400")
	// ServeContent suporta Range, necessário para o player de vídeo.
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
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
		Chat    string `json:"chat"`
		Text    string `json:"text"`
		ReplyTo string `json:"replyTo"`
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
	if user, ok := a.sessionUser(r); ok {
		if profile, err := a.getUserProfile(r.Context(), user); err == nil {
			text = signText(profile.Nickname, text)
		}
	}
	outgoing := &waE2E.Message{Conversation: &text}
	var quoted *quotedMessage
	if request.ReplyTo != "" {
		quoted = a.quotedMessage(r.Context(), request.Chat, request.ReplyTo)
	}
	if quoted != nil {
		quoteID, quoteSender, quoteText := quoted.ID, quoted.Sender, quoted.Text
		outgoing = &waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{
			Text: &text,
			ContextInfo: &waE2E.ContextInfo{
				StanzaID:      &quoteID,
				Participant:   &quoteSender,
				QuotedMessage: &waE2E.Message{Conversation: &quoteText},
			},
		}}
	}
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
		Text:       text,
		Status:     "sent",
	}
	if quoted != nil {
		message.ReplyTo = quoted.ID
		message.ReplyAuthor = quoted.SenderName
		message.ReplyPreview = truncate(quoted.Text, 120)
	}
	if err := a.insertMessage(r.Context(), message); err != nil {
		log.Printf("gravar mensagem enviada: %v", err)
	}
	if err := a.upsertChat(r.Context(), request.Chat, "", request.Text, ts); err != nil {
		log.Printf("atualizar chat: %v", err)
	}
	a.assignMineOnSend(r.Context(), request.Chat)
	writeJSON(w, http.StatusOK, message)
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

// handleSendMedia envia foto, vídeo, áudio ou arquivo pelo WhatsApp.
func (a *App) handleSendMedia(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		http.Error(w, "envio inválido ou grande demais", http.StatusBadRequest)
		return
	}
	chatID := strings.TrimSpace(r.FormValue("chat"))
	caption := strings.TrimSpace(r.FormValue("caption"))
	if chatID == "" {
		http.Error(w, "chat é obrigatório", http.StatusBadRequest)
		return
	}
	if !a.client.IsConnected() {
		http.Error(w, "WhatsApp desconectado", http.StatusServiceUnavailable)
		return
	}
	jid, err := parseChatJID(chatID)
	if err != nil {
		http.Error(w, "chat inválido", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "arquivo é obrigatório", http.StatusBadRequest)
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxUploadBytes+1))
	if err != nil {
		http.Error(w, "falha ao ler o arquivo", http.StatusBadRequest)
		return
	}
	if len(data) == 0 {
		http.Error(w, "arquivo vazio", http.StatusBadRequest)
		return
	}
	if len(data) > maxUploadBytes {
		http.Error(w, "arquivo grande demais (máx. 64 MB)", http.StatusRequestEntityTooLarge)
		return
	}

	mime := header.Header.Get("Content-Type")
	if mime == "" || mime == "application/octet-stream" {
		mime = http.DetectContentType(data)
	}
	kind, mediaType := mediaCategory(mime)
	fileName := header.Filename

	// assina a legenda com o apelido, como no envio de texto
	if caption != "" {
		if user, ok := a.sessionUser(r); ok {
			if profile, err := a.getUserProfile(r.Context(), user); err == nil {
				caption = signText(profile.Nickname, caption)
			}
		}
	}

	upload, err := a.client.Upload(r.Context(), data, mediaType)
	if err != nil {
		log.Printf("subir mídia: %v", err)
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	outgoing := buildMediaMessage(upload, mime, fileName, caption)
	response, err := a.client.SendMessage(r.Context(), jid, outgoing,
		whatsmeow.SendRequestExtra{MediaHandle: upload.Handle})
	if err != nil {
		log.Printf("enviar mídia: %v", err)
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	ts := response.Timestamp.Unix()
	if ts <= 0 {
		ts = time.Now().Unix()
	}
	id := string(response.ID)
	message := Message{
		ID:         id,
		Chat:       chatID,
		Sender:     ownJID(a.client),
		SenderName: "Você",
		FromMe:     true,
		TS:         ts,
		Text:       caption,
		Status:     "sent",
		HasMedia:   true,
		Mime:       mime,
		MediaKind:  kind,
		FileName:   fileName,
	}
	if err := a.insertMessage(r.Context(), message); err != nil {
		log.Printf("gravar mensagem enviada: %v", err)
	}
	if err := a.setMedia(r.Context(), id, kind, mime, fileName, data); err != nil {
		log.Printf("gravar mídia enviada: %v", err)
	}
	preview := caption
	if preview == "" {
		preview = "[" + kind + "]"
	}
	if err := a.upsertChat(r.Context(), chatID, "", preview, ts); err != nil {
		log.Printf("atualizar chat: %v", err)
	}
	a.assignMineOnSend(r.Context(), chatID)
	writeJSON(w, http.StatusOK, message)
}

// handleDone marca ou desmarca uma conversa como concluída.
func (a *App) handleDone(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Chat string `json:"chat"`
		Done bool   `json:"done"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	request.Chat = strings.TrimSpace(request.Chat)
	if request.Chat == "" {
		http.Error(w, "chat é obrigatório", http.StatusBadRequest)
		return
	}
	found, err := a.setChatDone(r.Context(), request.Chat, request.Done)
	if err != nil {
		serverError(w, err)
		return
	}
	if !found {
		http.Error(w, "conversa não encontrada", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// handleArchive arquiva ou desarquiva uma conversa.
func (a *App) handleArchive(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Chat     string `json:"chat"`
		Archived bool   `json:"archived"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	request.Chat = strings.TrimSpace(request.Chat)
	if request.Chat == "" {
		http.Error(w, "chat é obrigatório", http.StatusBadRequest)
		return
	}
	found, err := a.setChatArchived(r.Context(), request.Chat, request.Archived)
	if err != nil {
		serverError(w, err)
		return
	}
	if !found {
		http.Error(w, "conversa não encontrada", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// handleReact envia (ou remove, com emoji vazio) uma reação a uma mensagem.
func (a *App) handleReact(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Chat      string `json:"chat"`
		MessageID string `json:"messageId"`
		Emoji     string `json:"emoji"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	request.Chat = strings.TrimSpace(request.Chat)
	request.MessageID = strings.TrimSpace(request.MessageID)
	request.Emoji = strings.TrimSpace(request.Emoji)
	if request.Chat == "" || request.MessageID == "" {
		http.Error(w, "chat e messageId são obrigatórios", http.StatusBadRequest)
		return
	}
	if len(request.Emoji) > 32 {
		http.Error(w, "emoji inválido", http.StatusBadRequest)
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

	// remetente original entra na key da reação (essencial em grupos)
	sender := jid
	if raw, err := a.messageSender(r.Context(), request.MessageID); err == nil && raw != "" {
		if parsed, err := types.ParseJID(raw); err == nil {
			sender = parsed
		}
	}

	if _, err := a.client.SendMessage(r.Context(), jid,
		a.client.BuildReaction(jid, sender.ToNonAD(), request.MessageID, request.Emoji)); err != nil {
		log.Printf("enviar reação: %v", err)
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	if err := a.upsertReaction(r.Context(), request.MessageID, ownJID(a.client), request.Emoji); err != nil {
		log.Printf("gravar reação enviada: %v", err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// mediaCategory classifica o arquivo e escolhe o tipo de upload.
func mediaCategory(mime string) (string, whatsmeow.MediaType) {
	switch {
	case strings.HasPrefix(mime, "image/"):
		return "image", whatsmeow.MediaImage
	case strings.HasPrefix(mime, "video/"):
		return "video", whatsmeow.MediaVideo
	case strings.HasPrefix(mime, "audio/"):
		return "audio", whatsmeow.MediaAudio
	default:
		return "document", whatsmeow.MediaDocument
	}
}

// buildMediaMessage monta a mensagem de mídia a partir do upload.
func buildMediaMessage(upload whatsmeow.UploadResponse, mime, fileName, caption string) *waE2E.Message {
	switch {
	case strings.HasPrefix(mime, "image/"):
		return &waE2E.Message{ImageMessage: &waE2E.ImageMessage{
			URL:           &upload.URL,
			Mimetype:      &mime,
			Caption:       &caption,
			FileSHA256:    upload.FileSHA256,
			FileLength:    &upload.FileLength,
			MediaKey:      upload.MediaKey,
			FileEncSHA256: upload.FileEncSHA256,
			DirectPath:    &upload.DirectPath,
		}}
	case strings.HasPrefix(mime, "video/"):
		return &waE2E.Message{VideoMessage: &waE2E.VideoMessage{
			URL:           &upload.URL,
			Mimetype:      &mime,
			Caption:       &caption,
			FileSHA256:    upload.FileSHA256,
			FileLength:    &upload.FileLength,
			MediaKey:      upload.MediaKey,
			FileEncSHA256: upload.FileEncSHA256,
			DirectPath:    &upload.DirectPath,
		}}
	case strings.HasPrefix(mime, "audio/"):
		ptt := false
		return &waE2E.Message{AudioMessage: &waE2E.AudioMessage{
			URL:           &upload.URL,
			Mimetype:      &mime,
			FileSHA256:    upload.FileSHA256,
			FileLength:    &upload.FileLength,
			MediaKey:      upload.MediaKey,
			FileEncSHA256: upload.FileEncSHA256,
			DirectPath:    &upload.DirectPath,
			PTT:           &ptt,
		}}
	default:
		return &waE2E.Message{DocumentMessage: &waE2E.DocumentMessage{
			URL:           &upload.URL,
			Mimetype:      &mime,
			Caption:       &caption,
			FileName:      &fileName,
			FileSHA256:    upload.FileSHA256,
			FileLength:    &upload.FileLength,
			MediaKey:      upload.MediaKey,
			FileEncSHA256: upload.FileEncSHA256,
			DirectPath:    &upload.DirectPath,
		}}
	}
}

// signText assina a mensagem com o apelido em negrito, quando houver.
func signText(nickname, text string) string {
	if nickname == "" {
		return text
	}
	return "*" + nickname + ":*\n" + text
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
		types.HiddenUserServer, types.NewsletterServer, types.BroadcastServer,
		types.BotServer:
		return jid, nil
	default:
		return jid, fmt.Errorf("servidor de JID não suportado: %s", jid.Server)
	}
}
