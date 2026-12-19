package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
)

const schema = `
CREATE TABLE IF NOT EXISTS chats (
	id        TEXT PRIMARY KEY,
	name      TEXT NOT NULL DEFAULT '',
	last_text TEXT NOT NULL DEFAULT '',
	last_ts   BIGINT NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS messages (
	seq         INTEGER PRIMARY KEY AUTOINCREMENT,
	id          TEXT NOT NULL UNIQUE,
	chat        TEXT NOT NULL,
	sender      TEXT NOT NULL DEFAULT '',
	sender_name TEXT NOT NULL DEFAULT '',
	from_me     INTEGER NOT NULL DEFAULT 0,
	ts          BIGINT NOT NULL DEFAULT 0,
	text        TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_messages_chat_ts ON messages(chat, ts);
CREATE TABLE IF NOT EXISTS avatars (
	chat         TEXT PRIMARY KEY,
	picture_id   TEXT NOT NULL DEFAULT '',
	content_type TEXT NOT NULL DEFAULT '',
	data         BLOB,
	fetched_at   BIGINT NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS users (
	username      TEXT PRIMARY KEY,
	password_hash TEXT NOT NULL,
	created_at    BIGINT NOT NULL DEFAULT 0
);
`

func sqliteDSN(path string) string {
	query := url.Values{}
	query.Add("_pragma", "busy_timeout(30000)")
	query.Add("_pragma", "journal_mode(WAL)")
	query.Add("_pragma", "foreign_keys(ON)")
	query.Add("_txlock", "immediate")
	return "file:" + path + "?" + query.Encode()
}

func openDB(ctx context.Context, path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", sqliteDSN(path))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(8)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("abrir SQLite %s: %w", path, err)
	}
	if _, err := db.ExecContext(ctx, schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("criar esquema: %w", err)
	}
	return db, nil
}

func (a *App) upsertChat(ctx context.Context, chatID, name, lastText string, lastTS int64) error {
	_, err := a.db.ExecContext(ctx, `
INSERT INTO chats (id, name, last_text, last_ts) VALUES (?, ?, ?, ?)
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
VALUES (?, ?, ?, ?, ?, ?, ?)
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
		`SELECT id, name, last_text, last_ts FROM chats ORDER BY last_ts DESC, id ASC LIMIT ?`, limit)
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
FROM messages WHERE chat = ? ORDER BY ts ASC, seq ASC LIMIT ?`, chatID, limit)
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
