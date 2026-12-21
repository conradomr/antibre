-- Reações das mensagens (um emoji por remetente por mensagem).
CREATE TABLE IF NOT EXISTS reactions (
    message_id TEXT NOT NULL,
    sender     TEXT NOT NULL,
    emoji      TEXT NOT NULL,
    PRIMARY KEY (message_id, sender)
);

CREATE INDEX IF NOT EXISTS idx_reactions_message ON reactions (message_id);
