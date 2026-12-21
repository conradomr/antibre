-- Dados de perfil do usuário: nome exibível, apelido e foto.
ALTER TABLE users
    ADD COLUMN IF NOT EXISTS display_name TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS nickname     TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS avatar_mime  TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS avatar_data  BYTEA;
