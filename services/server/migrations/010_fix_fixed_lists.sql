-- Garante que as três listas padrão existam como fixas, mesmo quando
-- alguma delas já tinha sido criada manualmente antes.
INSERT INTO chat_lists (name, fixed)
SELECT seed.name, TRUE
FROM (VALUES ('Entrada'), ('Meus'), ('Outros')) AS seed(name)
WHERE NOT EXISTS (SELECT 1 FROM chat_lists l WHERE l.name = seed.name);

UPDATE chat_lists SET fixed = TRUE WHERE name IN ('Entrada', 'Meus', 'Outros');
