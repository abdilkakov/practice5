-- migrations/001_init.sql
-- Run this file first: psql -U postgres -d practice5 -f migrations/001_init.sql

CREATE TABLE IF NOT EXISTS users (
    id         SERIAL PRIMARY KEY,
    name       VARCHAR(100) NOT NULL,
    email      VARCHAR(150) NOT NULL UNIQUE,
    gender     VARCHAR(10)  NOT NULL CHECK (gender IN ('male', 'female', 'other')),
    birth_date DATE         NOT NULL,
    deleted_at TIMESTAMPTZ  DEFAULT NULL  -- NULL = active, NOT NULL = soft-deleted
);

CREATE TABLE IF NOT EXISTS user_friends (
    user_id   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    friend_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, friend_id),
    -- Prevent being friend with yourself
    CONSTRAINT no_self_friendship CHECK (user_id != friend_id)
);

-- Index for fast friend lookups
CREATE INDEX IF NOT EXISTS idx_user_friends_user_id   ON user_friends(user_id);
CREATE INDEX IF NOT EXISTS idx_user_friends_friend_id ON user_friends(friend_id);
