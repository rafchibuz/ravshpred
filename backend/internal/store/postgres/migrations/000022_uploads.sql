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

-- Preserve approval, expiry, votes and existing short links on upgrade.
UPDATE submissions s SET source_type='upload', channel_title='Видео зрителя'
FROM ravshtok_media rm
WHERE rm.submission_id=s.id AND rm.platform='upload' AND s.source_type='short_video';

-- Keep historical upload previews on this site even after an origin change.
UPDATE submissions s SET source_url='/api/uploads/preview/' || rm.external_id
FROM ravshtok_media rm
WHERE rm.submission_id=s.id AND rm.platform='upload' AND s.source_type='upload'
  AND rm.external_id ~ '^[0-9a-f]{32}$'
  AND s.source_url <> '/api/uploads/preview/' || rm.external_id;

CREATE TABLE IF NOT EXISTS upload_blocks (author uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE);
CREATE INDEX IF NOT EXISTS upload_history ON submissions(created_at DESC,id DESC) WHERE source_type='upload';
