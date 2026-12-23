-- Conversas arquivadas: não voltam para a Entrada nem tocam som com mensagens novas.
ALTER TABLE chats ADD COLUMN IF NOT EXISTS archived BOOLEAN NOT NULL DEFAULT FALSE;
