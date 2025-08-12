-- Segments table
CREATE TABLE IF NOT EXISTS segments
(
    name        VARCHAR(100) PRIMARY KEY,
    description TEXT                     NOT NULL,
    created_at  TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Users table
CREATE TABLE IF NOT EXISTS users
(
    user_id BIGINT PRIMARY KEY
);

-- User-Segments table
CREATE TABLE IF NOT EXISTS user_segments
(
    user_id      BIGINT                   NOT NULL,
    segment_name VARCHAR(100)             NOT NULL,
    PRIMARY KEY (user_id, segment_name),
    FOREIGN KEY (user_id) REFERENCES users (user_id) ON DELETE CASCADE,
    FOREIGN KEY (segment_name) REFERENCES segments (name) ON DELETE CASCADE
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_user_segments_user_id ON user_segments (user_id);
CREATE INDEX IF NOT EXISTS idx_user_segments_segment_name ON user_segments (segment_name);
CREATE INDEX IF NOT EXISTS idx_segments_created_at ON segments (created_at);

-- Trigger for automatic update `updated_at`
CREATE OR REPLACE FUNCTION update_updated_at_column() RETURNS TRIGGER AS
$$
BEGIN
    NEW.updated_at = NOW();
RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_segments_updated_at
BEFORE UPDATE ON segments
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();