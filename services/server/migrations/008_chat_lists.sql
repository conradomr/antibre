-- Listas de conversas (uma lista por chat).
CREATE TABLE IF NOT EXISTS chat_lists (
    id         BIGSERIAL PRIMARY KEY,
    name       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE chats
    ADD COLUMN IF NOT EXISTS list_id BIGINT REFERENCES chat_lists(id) ON DELETE SET NULL;
