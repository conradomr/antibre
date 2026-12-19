package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

const (
	avatarPhotoTTL    = 6 * time.Hour
	avatarNegativeTTL = 30 * time.Minute
	avatarMaxBytes    = 2 << 20
)

var avatarHTTPClient = &http.Client{Timeout: 8 * time.Second}

type cachedAvatar struct {
	PictureID   string
	ContentType string
	Data        []byte
	FetchedAt   int64
}

func (a *App) loadAvatar(ctx context.Context, chatID string) (*cachedAvatar, error) {
	var avatar cachedAvatar
	err := a.db.QueryRowContext(ctx,
		`SELECT picture_id, content_type, data, fetched_at FROM avatars WHERE chat = ?`, chatID).
		Scan(&avatar.PictureID, &avatar.ContentType, &avatar.Data, &avatar.FetchedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &avatar, nil
}

func (a *App) saveAvatar(ctx context.Context, chatID string, avatar cachedAvatar) error {
	_, err := a.db.ExecContext(ctx, `
INSERT INTO avatars (chat, picture_id, content_type, data, fetched_at) VALUES (?, ?, ?, ?, ?)
ON CONFLICT (chat) DO UPDATE SET
	picture_id = excluded.picture_id,
	content_type = excluded.content_type,
	data = excluded.data,
	fetched_at = excluded.fetched_at`,
		chatID, avatar.PictureID, avatar.ContentType, avatar.Data, avatar.FetchedAt)
	return err
}

// avatarFor devolve a foto do contato/grupo, com cache local no SQLite.
func (a *App) avatarFor(ctx context.Context, jid types.JID) (*cachedAvatar, error) {
	jid = jid.ToNonAD()
	chatID := jid.String()

	cached, err := a.loadAvatar(ctx, chatID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if cached != nil && avatarFresh(cached, now) {
		if len(cached.Data) == 0 {
			return nil, nil
		}
		return cached, nil
	}

	if !a.client.IsConnected() {
		return staleAvatar(cached), nil
	}

	params := &whatsmeow.GetProfilePictureParams{Preview: true}
	if cached != nil && cached.PictureID != "" {
		params.ExistingID = cached.PictureID
	}
	info, err := a.client.GetProfilePictureInfo(ctx, jid, params)
	if err != nil {
		if errors.Is(err, whatsmeow.ErrProfilePictureNotSet) || errors.Is(err, whatsmeow.ErrProfilePictureUnauthorized) {
			_ = a.saveAvatar(ctx, chatID, cachedAvatar{FetchedAt: now.Unix()})
			return nil, nil
		}
		log.Printf("buscar foto de %s: %v", jid, err)
		return staleAvatar(cached), nil
	}
	if info == nil || info.URL == "" {
		if cached != nil && len(cached.Data) > 0 && info == nil {
			return cached, nil
		}
		_ = a.saveAvatar(ctx, chatID, cachedAvatar{FetchedAt: now.Unix()})
		return nil, nil
	}

	data, contentType, err := downloadAvatar(ctx, info.URL)
	if err != nil {
		log.Printf("baixar foto de %s: %v", jid, err)
		return staleAvatar(cached), nil
	}
	updated := cachedAvatar{PictureID: info.ID, ContentType: contentType, Data: data, FetchedAt: now.Unix()}
	if err := a.saveAvatar(ctx, chatID, updated); err != nil {
		log.Printf("gravar foto de %s: %v", jid, err)
	}
	return &updated, nil
}

func avatarFresh(avatar *cachedAvatar, now time.Time) bool {
	ttl := avatarPhotoTTL
	if len(avatar.Data) == 0 {
		ttl = avatarNegativeTTL
	}
	return now.Unix()-avatar.FetchedAt < int64(ttl/time.Second)
}

func staleAvatar(avatar *cachedAvatar) *cachedAvatar {
	if avatar != nil && len(avatar.Data) > 0 {
		return avatar
	}
	return nil
}

func downloadAvatar(ctx context.Context, rawURL string) ([]byte, string, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return nil, "", fmt.Errorf("URL de foto inválida")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, "", err
	}
	request.Header.Set("Accept", "image/*")
	request.Header.Set("User-Agent", "lime/1.0")

	response, err := avatarHTTPClient.Do(request)
	if err != nil {
		return nil, "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("resposta %d ao baixar foto", response.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(response.Body, avatarMaxBytes+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) == 0 || len(data) > avatarMaxBytes {
		return nil, "", fmt.Errorf("foto inválida (%d bytes)", len(data))
	}
	contentType := http.DetectContentType(data)
	switch contentType {
	case "image/jpeg", "image/png", "image/webp", "image/gif":
	default:
		return nil, "", fmt.Errorf("formato de foto não suportado: %s", contentType)
	}
	return data, contentType, nil
}
