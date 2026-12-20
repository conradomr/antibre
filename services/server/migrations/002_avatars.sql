-- Fotos de perfil dos chats, guardadas no banco para o messenger exibir.
ALTER TABLE chats
    ADD COLUMN IF NOT EXISTS avatar_mime       TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS avatar_data       BYTEA,
    ADD COLUMN IF NOT EXISTS avatar_fetched_at TIMESTAMPTZ;
