-- Várias etiquetas por conversa (nome + cor cada uma).
CREATE TABLE IF NOT EXISTS chat_labels (
    id    BIGSERIAL PRIMARY KEY,
    chat  TEXT NOT NULL,
    label TEXT NOT NULL,
    color TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_chat_labels_chat ON chat_labels (chat);

-- migra a etiqueta única existente para a nova tabela
INSERT INTO chat_labels (chat, label, color)
SELECT id, label, label_color FROM chats
WHERE label <> ''
  AND NOT EXISTS (
    SELECT 1 FROM chat_labels cl WHERE cl.chat = chats.id AND cl.label = chats.label
  );

ALTER TABLE chats DROP COLUMN IF EXISTS label, DROP COLUMN IF EXISTS label_color;
