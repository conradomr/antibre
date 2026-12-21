-- Conversas concluídas: saem das listas e ficam na faixa de concluídos.
ALTER TABLE chats
    ADD COLUMN IF NOT EXISTS done BOOLEAN NOT NULL DEFAULT FALSE;
