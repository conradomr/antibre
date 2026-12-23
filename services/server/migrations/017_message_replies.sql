-- Respostas citadas: qual mensagem foi respondida e um resumo para exibir.
ALTER TABLE messages ADD COLUMN IF NOT EXISTS reply_to TEXT NOT NULL DEFAULT '';
ALTER TABLE messages ADD COLUMN IF NOT EXISTS reply_author TEXT NOT NULL DEFAULT '';
ALTER TABLE messages ADD COLUMN IF NOT EXISTS reply_preview TEXT NOT NULL DEFAULT '';
