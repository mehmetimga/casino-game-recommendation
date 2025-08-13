-- Create users table
CREATE TABLE IF NOT EXISTS users (
    user_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Create user preferences table
CREATE TABLE IF NOT EXISTS user_prefs (
    user_id UUID PRIMARY KEY REFERENCES users(user_id) ON DELETE CASCADE,
    languages TEXT[] DEFAULT '{en}',
    providers TEXT[] DEFAULT '{}',
    mechanics TEXT[] DEFAULT '{}',           -- e.g., slots, roulette, blackjack
    excluded_themes TEXT[] DEFAULT '{}',
    jurisdictions TEXT[] DEFAULT '{}',       -- server-enforced
    devices TEXT[] DEFAULT '{desktop,mobile}',
    max_age_rating TEXT DEFAULT '18+',
    discovery_bias INT DEFAULT 25,           -- 0..100 (more new/novel)
    popularity_weight INT DEFAULT 25,        -- 0..100 (crowd favorites)
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Create user events table (partitioned by time)
CREATE TABLE IF NOT EXISTS user_events (
    user_id UUID NOT NULL,
    game_id TEXT NOT NULL,
    event_type TEXT NOT NULL,      -- open, spin, session_end, like, dislike, bounce_5s, fav_add, fav_remove
    value FLOAT DEFAULT 1.0,       -- optional intensity (e.g., number of spins)
    ts TIMESTAMPTZ NOT NULL DEFAULT NOW()
) PARTITION BY RANGE (ts);

-- Create partition for current month
CREATE TABLE IF NOT EXISTS user_events_2024_01 PARTITION OF user_events
    FOR VALUES FROM ('2024-01-01') TO ('2024-02-01');

-- Create partition for next month
CREATE TABLE IF NOT EXISTS user_events_2024_02 PARTITION OF user_events
    FOR VALUES FROM ('2024-02-01') TO ('2024-03-01');

-- Create indexes
CREATE INDEX idx_user_events_user_id ON user_events (user_id);
CREATE INDEX idx_user_events_game_id ON user_events (game_id);
CREATE INDEX idx_user_events_type ON user_events (event_type);
CREATE INDEX idx_user_events_ts ON user_events (ts);

-- Create user profile vectors table (for caching)
CREATE TABLE IF NOT EXISTS user_profile_vectors (
    user_id UUID PRIMARY KEY REFERENCES users(user_id) ON DELETE CASCADE,
    sum_vec FLOAT[] NOT NULL,
    sum_weight FLOAT NOT NULL DEFAULT 0.0,
    history_game_ids TEXT[] DEFAULT '{}',
    last_updated TIMESTAMPTZ DEFAULT NOW()
);

-- Create function to update timestamp
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger for user_prefs
CREATE TRIGGER update_user_prefs_updated_at
    BEFORE UPDATE ON user_prefs
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at();

-- Insert demo user
INSERT INTO users (user_id) VALUES ('11111111-1111-1111-1111-111111111111');
INSERT INTO user_prefs (user_id) VALUES ('11111111-1111-1111-1111-111111111111');
