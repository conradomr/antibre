package main

import (
	"context"
	"log"
	"sort"
)

// upsertChat mantém a conversa com o texto e o horário da última mensagem.
func (a *App) upsertChat(ctx context.Context, chatID, name, lastText string, lastTS int64) error {
	_, err := a.db.ExecContext(ctx, `
INSERT INTO chats (id, name, last_text, last_ts) VALUES ($1, $2, $3, $4)
ON CONFLICT (id) DO UPDATE SET
	name = CASE WHEN chats.name = '' AND excluded.name <> '' THEN excluded.name ELSE chats.name END,
	last_text = excluded.last_text,
	last_ts = excluded.last_ts`,
		chatID, name, lastText, lastTS)
	return err
}

type Message struct {
	ID           string     `json:"id"`
	Chat         string     `json:"chat"`
	Sender       string     `json:"sender"`
	SenderName   string     `json:"senderName"`
	FromMe       bool       `json:"fromMe"`
	TS           int64      `json:"ts"`
	Text         string     `json:"text"`
	Status       string     `json:"status,omitempty"`
	HasMedia     bool       `json:"hasMedia"`
	Mime         string     `json:"mime,omitempty"`
	MediaKind    string     `json:"mediaKind,omitempty"`
	FileName     string     `json:"fileName,omitempty"`
	ReplyTo      string     `json:"replyTo,omitempty"`
	ReplyAuthor  string     `json:"replyAuthor,omitempty"`
	ReplyPreview string     `json:"replyPreview,omitempty"`
	Reactions    []Reaction `json:"reactions,omitempty"`
}

type Reaction struct {
	Emoji string `json:"emoji"`
	Count int    `json:"count"`
	Mine  bool   `json:"mine"`
}

func (a *App) insertMessage(ctx context.Context, message Message) error {
	_, err := a.db.ExecContext(ctx, `
INSERT INTO messages (id, chat, sender, sender_name, from_me, ts, text, status,
                      reply_to, reply_author, reply_preview)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
ON CONFLICT (id) DO NOTHING`,
		message.ID, message.Chat, message.Sender, message.SenderName, message.FromMe, message.TS,
		message.Text, message.Status, message.ReplyTo, message.ReplyAuthor, message.ReplyPreview)
	return err
}

// updateMessageStatus só melhora o status (sent < delivered < read).
func (a *App) updateMessageStatus(ctx context.Context, messageID, status string) error {
	_, err := a.db.ExecContext(ctx, `
UPDATE messages SET status = $2
WHERE id = $1 AND CASE $2
    WHEN 'read' THEN status <> 'read'
    WHEN 'delivered' THEN status NOT IN ('delivered', 'read')
    WHEN 'sent' THEN status = ''
    ELSE false
END`, messageID, status)
	return err
}

// updateMessageText aplica o texto de uma edição à mensagem original.
func (a *App) updateMessageText(ctx context.Context, messageID, text string) error {
	_, err := a.db.ExecContext(ctx, `UPDATE messages SET text = $2 WHERE id = $1`, messageID, text)
	return err
}

type ChatLabel struct {
	ID    int64  `json:"id"`
	Label string `json:"label"`
	Color string `json:"color"`
}

type Chat struct {
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	LastText string      `json:"lastText"`
	LastTS   int64       `json:"lastTs"`
	Avatar   bool        `json:"avatar"`
	Labels   []ChatLabel `json:"labels"`
	ListID   int64       `json:"listId"`
	Done     bool        `json:"done"`
	Archived bool        `json:"archived"`
}

func (a *App) listChats(ctx context.Context, limit int) ([]Chat, error) {
	rows, err := a.db.QueryContext(ctx,
		`SELECT id, name, last_text, last_ts, avatar_data IS NOT NULL, COALESCE(list_id, 0), done, archived
		 FROM chats ORDER BY last_ts DESC, id ASC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	chats := make([]Chat, 0, limit)
	index := make(map[string]int, limit)
	for rows.Next() {
		var chat Chat
		if err := rows.Scan(&chat.ID, &chat.Name, &chat.LastText, &chat.LastTS, &chat.Avatar,
			&chat.ListID, &chat.Done, &chat.Archived); err != nil {
			return nil, err
		}
		chat.Labels = []ChatLabel{}
		index[chat.ID] = len(chats)
		chats = append(chats, chat)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	labelRows, err := a.db.QueryContext(ctx, `SELECT id, chat, label, color FROM chat_labels ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer labelRows.Close()
	for labelRows.Next() {
		var chat string
		var label ChatLabel
		if err := labelRows.Scan(&label.ID, &chat, &label.Label, &label.Color); err != nil {
			return nil, err
		}
		if position, ok := index[chat]; ok {
			chats[position].Labels = append(chats[position].Labels, label)
		}
	}
	return chats, labelRows.Err()
}

// addChatLabel cria uma etiqueta numa conversa e devolve o id gerado.
func (a *App) addChatLabel(ctx context.Context, chatID, label, color string) (int64, error) {
	var id int64
	err := a.db.QueryRowContext(ctx,
		`INSERT INTO chat_labels (chat, label, color) VALUES ($1, $2, $3) RETURNING id`,
		chatID, label, color).Scan(&id)
	return id, err
}

func (a *App) deleteChatLabel(ctx context.Context, id int64) (bool, error) {
	result, err := a.db.ExecContext(ctx, `DELETE FROM chat_labels WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	return affected > 0, err
}

type ChatList struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Fixed bool   `json:"fixed"`
}

func (a *App) listChatLists(ctx context.Context) ([]ChatList, error) {
	rows, err := a.db.QueryContext(ctx, `
SELECT id, name, fixed FROM chat_lists
ORDER BY fixed DESC, CASE name WHEN 'Entrada' THEN 0 WHEN 'Meus' THEN 1 WHEN 'Outros' THEN 2 ELSE 3 END, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lists := make([]ChatList, 0)
	for rows.Next() {
		var list ChatList
		if err := rows.Scan(&list.ID, &list.Name, &list.Fixed); err != nil {
			return nil, err
		}
		lists = append(lists, list)
	}
	return lists, rows.Err()
}

func (a *App) createChatList(ctx context.Context, name string) (ChatList, error) {
	var list ChatList
	err := a.db.QueryRowContext(ctx,
		`INSERT INTO chat_lists (name) VALUES ($1) RETURNING id, name, fixed`, name).
		Scan(&list.ID, &list.Name, &list.Fixed)
	return list, err
}

// renameChatList e deleteChatList não mexem nas listas fixas.
func (a *App) renameChatList(ctx context.Context, id int64, name string) (bool, error) {
	result, err := a.db.ExecContext(ctx,
		`UPDATE chat_lists SET name = $2 WHERE id = $1 AND NOT fixed`, id, name)
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	return affected > 0, err
}

func (a *App) deleteChatList(ctx context.Context, id int64) (bool, error) {
	result, err := a.db.ExecContext(ctx, `DELETE FROM chat_lists WHERE id = $1 AND NOT fixed`, id)
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	return affected > 0, err
}

// assignChatList põe a conversa na lista (0 = sem lista).
func (a *App) assignChatList(ctx context.Context, chatID string, listID int64) (bool, error) {
	result, err := a.db.ExecContext(ctx,
		`UPDATE chats SET list_id = NULLIF($2, 0) WHERE id = $1`, chatID, listID)
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	return affected > 0, err
}

// assignMineOnSend põe a conversa em "Meus" a cada mensagem enviada.
// Enviar também desarquiva: arquivado só volta assim ou pelo desarquivar explícito.
func (a *App) assignMineOnSend(ctx context.Context, chatID string) {
	_, err := a.db.ExecContext(ctx, `
UPDATE chats SET list_id = (SELECT id FROM chat_lists WHERE name = 'Meus' AND fixed LIMIT 1),
                 done = FALSE,
                 archived = FALSE
WHERE id = $1`, chatID)
	if err != nil {
		log.Printf("mover conversa para Meus: %v", err)
	}
}

// reopenChatOnIncoming tira do concluído: mensagem recebida volta para a Entrada.
// Conversa arquivada fica intocada.
func (a *App) reopenChatOnIncoming(ctx context.Context, chatID string) {
	_, err := a.db.ExecContext(ctx,
		`UPDATE chats SET done = FALSE, list_id = NULL WHERE id = $1 AND done AND NOT archived`, chatID)
	if err != nil {
		log.Printf("reabrir conversa: %v", err)
	}
}

func (a *App) setChatDone(ctx context.Context, chatID string, done bool) (bool, error) {
	result, err := a.db.ExecContext(ctx, `UPDATE chats SET done = $2 WHERE id = $1`, chatID, done)
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	return affected > 0, err
}

// setChatArchived arquiva ou desarquiva uma conversa.
func (a *App) setChatArchived(ctx context.Context, chatID string, archived bool) (bool, error) {
	result, err := a.db.ExecContext(ctx,
		`UPDATE chats SET archived = $2 WHERE id = $1`, chatID, archived)
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	return affected > 0, err
}

type quotedMessage struct {
	ID         string
	Sender     string
	SenderName string
	Text       string
	FromMe     bool
}

// quotedMessage carrega a mensagem citada (da mesma conversa).
func (a *App) quotedMessage(ctx context.Context, chatID, messageID string) *quotedMessage {
	var quoted quotedMessage
	err := a.db.QueryRowContext(ctx, `
SELECT id, sender, sender_name, text, from_me FROM messages WHERE id = $1 AND chat = $2`,
		messageID, chatID).
		Scan(&quoted.ID, &quoted.Sender, &quoted.SenderName, &quoted.Text, &quoted.FromMe)
	if err != nil {
		return nil
	}
	return &quoted
}

type UserProfile struct {
	Name      string `json:"name"`
	Nickname  string `json:"nickname"`
	HasAvatar bool   `json:"hasAvatar"`
}

func (a *App) getUserProfile(ctx context.Context, username string) (UserProfile, error) {
	var profile UserProfile
	err := a.db.QueryRowContext(ctx, `
SELECT COALESCE(NULLIF(display_name, ''), username), nickname, avatar_data IS NOT NULL
FROM users WHERE username = $1`, username).
		Scan(&profile.Name, &profile.Nickname, &profile.HasAvatar)
	return profile, err
}

func (a *App) updateUserProfile(ctx context.Context, username, name, nickname string) error {
	_, err := a.db.ExecContext(ctx,
		`UPDATE users SET display_name = $2, nickname = $3 WHERE username = $1`,
		username, name, nickname)
	return err
}

func (a *App) setUserAvatar(ctx context.Context, username, mime string, data []byte) error {
	_, err := a.db.ExecContext(ctx,
		`UPDATE users SET avatar_mime = $2, avatar_data = $3 WHERE username = $1`,
		username, mime, data)
	return err
}

func (a *App) getUserAvatar(ctx context.Context, username string) (string, []byte, error) {
	var mime string
	var data []byte
	err := a.db.QueryRowContext(ctx,
		`SELECT avatar_mime, avatar_data FROM users WHERE username = $1 AND avatar_data IS NOT NULL`,
		username).Scan(&mime, &data)
	return mime, data, err
}

// setChatAvatar guarda a foto de perfil baixada e marca a tentativa.
func (a *App) setChatAvatar(ctx context.Context, chatID, mime string, data []byte) error {
	_, err := a.db.ExecContext(ctx, `
UPDATE chats SET avatar_mime = $2, avatar_data = $3, avatar_fetched_at = now() WHERE id = $1`,
		chatID, mime, data)
	return err
}

// markAvatarAttempt registra uma tentativa sem foto (contato sem foto ou
// privacidade), para não insistir a cada mensagem.
func (a *App) markAvatarAttempt(ctx context.Context, chatID string) {
	_, _ = a.db.ExecContext(ctx,
		`UPDATE chats SET avatar_fetched_at = now() WHERE id = $1`, chatID)
}

func (a *App) chatAvatar(ctx context.Context, chatID string) (string, []byte, error) {
	var mime string
	var data []byte
	err := a.db.QueryRowContext(ctx,
		`SELECT avatar_mime, avatar_data FROM chats WHERE id = $1 AND avatar_data IS NOT NULL`,
		chatID).Scan(&mime, &data)
	return mime, data, err
}

// avatarDue diz se vale tentar buscar a foto: nunca tentou ou passou do TTL.
func (a *App) avatarDue(ctx context.Context, chatID string) bool {
	var due bool
	err := a.db.QueryRowContext(ctx, `
SELECT COALESCE(avatar_fetched_at IS NULL OR avatar_fetched_at < now() - interval '7 days', true)
FROM chats WHERE id = $1`, chatID).Scan(&due)
	return err == nil && due
}

// chatsForAvatar lista chats cuja foto está faltando ou vencida.
func (a *App) chatsForAvatar(ctx context.Context, limit int) ([]string, error) {
	rows, err := a.db.QueryContext(ctx, `
SELECT id FROM chats
WHERE avatar_fetched_at IS NULL OR avatar_fetched_at < now() - interval '7 days'
ORDER BY last_ts DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := make([]string, 0, limit)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (a *App) listMessages(ctx context.Context, chatID string, limit int) ([]Message, error) {
	// as mais recentes primeiro (LIMIT corta o fim da conversa), depois inverte
	// para a ordem cronológica de exibição.
	rows, err := a.db.QueryContext(ctx, `
SELECT m.id, m.chat, m.sender, m.sender_name, m.from_me, m.ts, m.text, m.status,
       COALESCE(md.mime, ''), COALESCE(md.kind, ''), COALESCE(md.file_name, ''),
       m.reply_to, m.reply_author, m.reply_preview
FROM messages m LEFT JOIN media md ON md.id = m.id
WHERE m.chat = $1 ORDER BY m.ts DESC, m.seq DESC LIMIT $2`, chatID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	messages := make([]Message, 0)
	for rows.Next() {
		var message Message
		if err := rows.Scan(&message.ID, &message.Chat, &message.Sender, &message.SenderName,
			&message.FromMe, &message.TS, &message.Text, &message.Status,
			&message.Mime, &message.MediaKind, &message.FileName,
			&message.ReplyTo, &message.ReplyAuthor, &message.ReplyPreview); err != nil {
			return nil, err
		}
		message.HasMedia = message.Mime != ""
		messages = append(messages, message)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}
	if err := a.attachReactions(ctx, messages); err != nil {
		return nil, err
	}
	return messages, nil
}

// attachReactions agrupa as reações nas mensagens devolvidas.
func (a *App) attachReactions(ctx context.Context, messages []Message) error {
	if len(messages) == 0 {
		return nil
	}
	rows, err := a.db.QueryContext(ctx, `SELECT message_id, sender, emoji FROM reactions`)
	if err != nil {
		return err
	}
	defer rows.Close()

	own := ownJID(a.client)
	position := make(map[string]int, len(messages))
	for i := range messages {
		position[messages[i].ID] = i
	}
	type group struct {
		count int
		mine  bool
	}
	pending := make(map[int]map[string]*group)
	for rows.Next() {
		var messageID, sender, emoji string
		if err := rows.Scan(&messageID, &sender, &emoji); err != nil {
			return err
		}
		index, ok := position[messageID]
		if !ok || emoji == "" {
			continue
		}
		if pending[index] == nil {
			pending[index] = make(map[string]*group)
		}
		entry := pending[index][emoji]
		if entry == nil {
			entry = &group{}
			pending[index][emoji] = entry
		}
		entry.count++
		if sender == own {
			entry.mine = true
		}
	}
	for index, emojis := range pending {
		reactions := make([]Reaction, 0, len(emojis))
		for emoji, entry := range emojis {
			reactions = append(reactions, Reaction{Emoji: emoji, Count: entry.count, Mine: entry.mine})
		}
		sort.Slice(reactions, func(i, j int) bool { return reactions[i].Emoji < reactions[j].Emoji })
		messages[index].Reactions = reactions
	}
	return rows.Err()
}

// upsertReaction grava (ou remove, com emoji vazio) a reação de alguém.
func (a *App) upsertReaction(ctx context.Context, messageID, sender, emoji string) error {
	if emoji == "" {
		_, err := a.db.ExecContext(ctx,
			`DELETE FROM reactions WHERE message_id = $1 AND sender = $2`, messageID, sender)
		return err
	}
	_, err := a.db.ExecContext(ctx, `
INSERT INTO reactions (message_id, sender, emoji) VALUES ($1, $2, $3)
ON CONFLICT (message_id, sender) DO UPDATE SET emoji = excluded.emoji`,
		messageID, sender, emoji)
	return err
}

func (a *App) messageSender(ctx context.Context, messageID string) (string, error) {
	var sender string
	err := a.db.QueryRowContext(ctx,
		`SELECT sender FROM messages WHERE id = $1`, messageID).Scan(&sender)
	return sender, err
}

// setMedia guarda a mídia baixada de uma mensagem.
func (a *App) setMedia(ctx context.Context, messageID, kind, mime, fileName string, data []byte) error {
	_, err := a.db.ExecContext(ctx, `
INSERT INTO media (id, kind, mime, file_name, data) VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (id) DO UPDATE SET
    kind = excluded.kind,
    mime = excluded.mime,
    file_name = CASE WHEN excluded.file_name <> '' THEN excluded.file_name ELSE media.file_name END,
    data = excluded.data`,
		messageID, kind, mime, fileName, data)
	return err
}

func (a *App) getMedia(ctx context.Context, messageID string) (string, []byte, error) {
	var mime string
	var data []byte
	err := a.db.QueryRowContext(ctx,
		`SELECT mime, data FROM media WHERE id = $1 AND data IS NOT NULL`, messageID).
		Scan(&mime, &data)
	return mime, data, err
}
