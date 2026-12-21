-- Nome do arquivo original das mídias (documentos etc.).
ALTER TABLE media
    ADD COLUMN IF NOT EXISTS file_name TEXT NOT NULL DEFAULT '';
