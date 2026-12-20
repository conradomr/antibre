-- Diferencia figurinha de imagem comum na mídia guardada.
ALTER TABLE media
    ADD COLUMN IF NOT EXISTS kind TEXT NOT NULL DEFAULT 'image';
