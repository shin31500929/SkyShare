-- 写真から取り出した空の色（#RRGGBB）。取り出せなかった投稿と、この機能より前の投稿は NULL
ALTER TABLE posts
    ADD COLUMN sky_color CHAR(7),
    ADD CONSTRAINT posts_sky_color_format
        CHECK (sky_color IS NULL OR sky_color ~ '^#[0-9A-F]{6}$');

-- 空のリアクション（1つの投稿に、種類ごとに1回ずつ付けられる）
CREATE TABLE post_reactions (
    post_id UUID NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind VARCHAR(12) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (post_id, user_id, kind),
    CONSTRAINT post_reactions_kind_check
        CHECK (kind IN ('beautiful', 'same_sky', 'healing', 'want_to_go'))
);

CREATE INDEX idx_post_reactions_user_id ON post_reactions (user_id);

-- 1年前の空を探すときに使う
CREATE INDEX idx_posts_slot_date ON posts (slot_date);

ALTER TABLE notification_settings
    -- 1年前の空のお知らせ
    ADD COLUMN memories BOOLEAN NOT NULL DEFAULT TRUE,
    -- 23時〜7時はおすそわけを送らない
    ADD COLUMN quiet_hours BOOLEAN NOT NULL DEFAULT TRUE;

-- 1年前の空も、同じ日に2回送らないよう記録する
ALTER TABLE notification_deliveries
    DROP CONSTRAINT notification_deliveries_slot_check,
    ADD CONSTRAINT notification_deliveries_slot_check
        CHECK (time_slot IN ('morning', 'day', 'evening', 'night', 'memory'));
