ALTER TABLE comments
    ADD COLUMN mentions JSONB NOT NULL DEFAULT '[]'::jsonb;
