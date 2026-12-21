-- Status de entrega das mensagens enviadas: '' | sent | delivered | read.
ALTER TABLE messages
    ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT '';
