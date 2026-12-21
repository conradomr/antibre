-- Listas fixas padrão: Entrada, Meus e Outros.
ALTER TABLE chat_lists
    ADD COLUMN IF NOT EXISTS fixed BOOLEAN NOT NULL DEFAULT FALSE;

INSERT INTO chat_lists (name, fixed)
SELECT seed.name, TRUE
FROM (VALUES ('Entrada'), ('Meus'), ('Outros')) AS seed(name)
WHERE NOT EXISTS (
    SELECT 1 FROM chat_lists l WHERE l.name = seed.name
);
