-- Etiqueta por conversa: nome livre + cor escolhida pelo usuário.
ALTER TABLE chats
    ADD COLUMN IF NOT EXISTS label       TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS label_color TEXT NOT NULL DEFAULT '';
