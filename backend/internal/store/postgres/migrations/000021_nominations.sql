CREATE TABLE IF NOT EXISTS recap_2026_profiles (
    twitch_id text PRIMARY KEY, login text NOT NULL, avatar text NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS recap_profiles_login ON recap_2026_profiles(login, updated_at DESC);
CREATE TABLE IF NOT EXISTS recap_2026_votes (
    voter uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    category text NOT NULL, candidate text NOT NULL REFERENCES recap_2026_profiles(twitch_id),
    PRIMARY KEY(voter, category)
);
CREATE TABLE IF NOT EXISTS recap_2026_counts (
    category text NOT NULL, candidate text NOT NULL, votes int NOT NULL CHECK(votes >= 0),
    PRIMARY KEY(category, candidate)
);
CREATE INDEX IF NOT EXISTS recap_leaders ON recap_2026_counts(category,votes DESC,candidate);
CREATE TABLE IF NOT EXISTS recap_2026_totals (
    category text PRIMARY KEY, total int NOT NULL DEFAULT 0
);
CREATE OR REPLACE FUNCTION recap_2026_tally() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'UPDATE' AND NEW.candidate = OLD.candidate THEN RETURN NEW; END IF;
    IF TG_OP <> 'INSERT' THEN
        UPDATE recap_2026_counts SET votes = votes-1 WHERE category=OLD.category AND candidate=OLD.candidate;
    END IF;
    IF TG_OP <> 'DELETE' THEN
        INSERT INTO recap_2026_counts VALUES(NEW.category, NEW.candidate, 1)
        ON CONFLICT(category,candidate) DO UPDATE SET votes=recap_2026_counts.votes+1;
    END IF;
    IF TG_OP = 'INSERT' THEN
        INSERT INTO recap_2026_totals VALUES(NEW.category,1)
        ON CONFLICT(category) DO UPDATE SET total=recap_2026_totals.total+1;
    ELSIF TG_OP = 'DELETE' THEN
        UPDATE recap_2026_totals SET total=total-1 WHERE category=OLD.category;
    END IF;
    RETURN NULL;
END $$;
CREATE OR REPLACE TRIGGER recap_2026_vote_changed AFTER INSERT OR UPDATE OR DELETE ON recap_2026_votes
FOR EACH ROW EXECUTE FUNCTION recap_2026_tally();

CREATE TABLE IF NOT EXISTS recap_2026_choice (
    category text PRIMARY KEY, voter uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    candidate text NOT NULL REFERENCES recap_2026_profiles(twitch_id)
);

ALTER TABLE recap_2026_profiles ADD COLUMN IF NOT EXISTS url text NOT NULL DEFAULT '';
ALTER TABLE recap_2026_profiles ADD COLUMN IF NOT EXISTS channel text NOT NULL DEFAULT '';

-- Preserve the existing choice by Ravshan and split off earlier streamer ballots once.
DO $$
BEGIN
 IF EXISTS (SELECT FROM pg_constraint WHERE conrelid='recap_2026_choice'::regclass
            AND contype='p' AND cardinality(conkey)=1) THEN
   ALTER TABLE recap_2026_choice DROP CONSTRAINT recap_2026_choice_pkey,
       ADD PRIMARY KEY(category,voter);
   WITH moved AS (
     DELETE FROM recap_2026_votes v USING users u WHERE u.id=v.voter
       AND u.twitch_id IS NOT NULL AND lower(u.twitch_login) IN
       ('ravshann','steel','renatko','tadzh','dedadam','beton011','murobenzoo','dankzlv','vitollo_13','blslan','tengoone')
     RETURNING v.category,v.voter,v.candidate
   ) INSERT INTO recap_2026_choice SELECT * FROM moved ON CONFLICT DO NOTHING;
 END IF;
END $$;
CREATE INDEX IF NOT EXISTS recap_choices_by_candidate ON recap_2026_choice(category,candidate);

-- Keep prefix search indexed while the first annual snapshot is being built.
CREATE INDEX IF NOT EXISTS recap_all_login_prefix
    ON twitch_rating_snapshot_entries ((lower(payload->>'login') COLLATE "C"), user_id)
    WHERE snapshot_key='all:all';
CREATE INDEX IF NOT EXISTS recap_2026_login_prefix
    ON twitch_rating_snapshot_entries ((lower(payload->>'login') COLLATE "C"), user_id)
    WHERE snapshot_key='all:2026';

-- Car labels are public. Authorship and merge history are visible only to the owner.
CREATE TABLE IF NOT EXISTS recap_2026_cars (
    candidate text PRIMARY KEY REFERENCES recap_2026_profiles(twitch_id),
    submitted_by uuid REFERENCES users(id) ON DELETE SET NULL,
    merged_into text REFERENCES recap_2026_cars(candidate),
    merged_by uuid REFERENCES users(id) ON DELETE SET NULL,
    merged_at timestamptz,
    CHECK (starts_with(candidate, 'car:') AND candidate IS DISTINCT FROM merged_into)
);
CREATE INDEX IF NOT EXISTS recap_car_merges ON recap_2026_cars(merged_into) WHERE merged_into IS NOT NULL;
-- Pre-existing options have no known submitter.
INSERT INTO recap_2026_cars(candidate)
SELECT twitch_id FROM recap_2026_profiles WHERE twitch_id LIKE 'car:%'
ON CONFLICT DO NOTHING;
CREATE INDEX IF NOT EXISTS recap_car_labels ON recap_2026_profiles(lower(login)) WHERE twitch_id LIKE 'car:%';

CREATE TABLE IF NOT EXISTS recap_2026_moderation (
    category text NOT NULL,
    candidate text NOT NULL REFERENCES recap_2026_profiles(twitch_id),
    label text NOT NULL DEFAULT '',
    hidden boolean NOT NULL DEFAULT false,
    PRIMARY KEY(category, candidate)
);
