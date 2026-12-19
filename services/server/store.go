package main

import (
	"context"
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
	ID         string `json:"id"`
	Chat       string `json:"chat"`
	Sender     string `json:"sender"`
	SenderName string `json:"senderName"`
	FromMe     bool   `json:"fromMe"`
	TS         int64  `json:"ts"`
	Text       string `json:"text"`
}

func (a *App) insertMessage(ctx context.Context, message Message) error {
	_, err := a.db.ExecContext(ctx, `
INSERT INTO messages (id, chat, sender, sender_name, from_me, ts, text)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (id) DO NOTHING`,
		message.ID, message.Chat, message.Sender, message.SenderName, message.FromMe, message.TS, message.Text)
	return err
}

type Chat struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	LastText string `json:"lastText"`
	LastTS   int64  `json:"lastTs"`
}

func (a *App) listChats(ctx context.Context, limit int) ([]Chat, error) {
	rows, err := a.db.QueryContext(ctx,
		`SELECT id, name, last_text, last_ts FROM chats ORDER BY last_ts DESC, id ASC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	chats := make([]Chat, 0, limit)
	for rows.Next() {
		var chat Chat
		if err := rows.Scan(&chat.ID, &chat.Name, &chat.LastText, &chat.LastTS); err != nil {
			return nil, err
		}
		chats = append(chats, chat)
	}
	return chats, rows.Err()
}

func (a *App) listMessages(ctx context.Context, chatID string, limit int) ([]Message, error) {
	rows, err := a.db.QueryContext(ctx, `
SELECT id, chat, sender, sender_name, from_me, ts, text
FROM messages WHERE chat = $1 ORDER BY ts ASC, seq ASC LIMIT $2`, chatID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	messages := make([]Message, 0)
	for rows.Next() {
		var message Message
		if err := rows.Scan(&message.ID, &message.Chat, &message.Sender, &message.SenderName,
			&message.FromMe, &message.TS, &message.Text); err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}
	return messages, rows.Err()
}
