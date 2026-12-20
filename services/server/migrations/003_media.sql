-- Mídia das mensagens (por enquanto imagens), guardada no banco.
CREATE TABLE IF NOT EXISTS media (
    id         TEXT PRIMARY KEY, -- mesmo id da mensagem
    mime       TEXT NOT NULL DEFAULT '',
    data       BYTEA,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
