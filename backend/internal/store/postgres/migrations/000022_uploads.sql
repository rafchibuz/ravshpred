DO $$
BEGIN
 IF NOT EXISTS (SELECT 1 FROM pg_attribute WHERE attrelid='ravshtok_media'::regclass
                AND attname='share_code' AND NOT attisdropped) THEN
    ALTER TABLE ravshtok_media DROP CONSTRAINT ravshtok_media_platform_check,
        ADD CONSTRAINT ravshtok_media_platform_check CHECK(platform IN ('tiktok','instagram','upload')),
        ADD COLUMN share_code text NOT NULL DEFAULT translate(encode(gen_random_bytes(6),'base64'),'+/','-_');
 END IF;
END $$;
CREATE UNIQUE INDEX IF NOT EXISTS ravshtok_short_links ON ravshtok_media(share_code);
CREATE UNIQUE INDEX IF NOT EXISTS ravshtok_remote_ids ON ravshtok_media(external_id) WHERE platform='upload';
CREATE TABLE IF NOT EXISTS ravshtok_upload_tickets (
    author uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    issued_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS ravshtok_tickets_author ON ravshtok_upload_tickets(author,issued_at);
CREATE INDEX IF NOT EXISTS ravshtok_tickets_time ON ravshtok_upload_tickets(issued_at);
