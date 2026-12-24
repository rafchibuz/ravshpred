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

-- Only the combined annual snapshot participates in autocomplete.
CREATE INDEX IF NOT EXISTS recap_2026_login_prefix
    ON twitch_rating_snapshot_entries ((lower(payload->>'login') COLLATE "C"), user_id)
    WHERE snapshot_key='all:2026';
