-- =========================================
-- 1. Users
-- =========================================

CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    username VARCHAR(30) NOT NULL,
    display_name VARCHAR(50) NOT NULL,
    bio VARCHAR(500),

    avatar_key TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT users_username_format
        CHECK (username ~ '^[a-zA-Z0-9_]{3,30}$')
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_username_lower
    ON users (LOWER(username));


-- =========================================
-- 2. Posts
-- =========================================

CREATE TABLE IF NOT EXISTS posts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL REFERENCES users(id)
        ON DELETE CASCADE,

    image_key TEXT NOT NULL,
    caption VARCHAR(500),

    captured_at TIMESTAMPTZ NOT NULL,

    latitude DOUBLE PRECISION,
    longitude DOUBLE PRECISION,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT posts_location_pair
        CHECK (
            (latitude IS NULL AND longitude IS NULL)
            OR
            (latitude BETWEEN -90 AND 90
             AND longitude BETWEEN -180 AND 180)
        )
);

CREATE INDEX IF NOT EXISTS idx_posts_created_at
    ON posts (created_at DESC);

CREATE INDEX IF NOT EXISTS idx_posts_user_id_created_at
    ON posts (user_id, created_at DESC);


-- =========================================
-- 3. Likes
-- =========================================

CREATE TABLE IF NOT EXISTS likes (
    user_id UUID NOT NULL REFERENCES users(id)
        ON DELETE CASCADE,

    post_id UUID NOT NULL REFERENCES posts(id)
        ON DELETE CASCADE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (user_id, post_id)
);

CREATE INDEX IF NOT EXISTS idx_likes_post_id
    ON likes (post_id);


-- =========================================
-- 4. Follows
-- =========================================

CREATE TABLE IF NOT EXISTS follows (
    follower_id UUID NOT NULL REFERENCES users(id)
        ON DELETE CASCADE,

    following_id UUID NOT NULL REFERENCES users(id)
        ON DELETE CASCADE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (follower_id, following_id),

    CONSTRAINT follows_no_self_follow
        CHECK (follower_id <> following_id)
);

CREATE INDEX IF NOT EXISTS idx_follows_following_id
    ON follows (following_id);


-- =========================================
-- Migration complete
-- =========================================

SELECT 'SkyShare database schema initialized' AS result;
