-- 投稿の時間帯（早朝・昼・夕方・夜）と天気、撮影地の日の出・日の入り
ALTER TABLE posts
    ADD COLUMN time_slot VARCHAR(10),
    ADD COLUMN slot_date DATE,
    ADD COLUMN time_zone TEXT,
    ADD COLUMN sunrise_at TIMESTAMPTZ,
    ADD COLUMN sunset_at TIMESTAMPTZ,
    ADD COLUMN weather_code SMALLINT,
    ADD COLUMN temperature_c REAL,
    ADD COLUMN cloud_cover SMALLINT,
    ADD CONSTRAINT posts_time_slot_check
        CHECK (time_slot IS NULL OR time_slot IN ('morning', 'day', 'evening', 'night')),
    ADD CONSTRAINT posts_time_slot_date_pair
        CHECK ((time_slot IS NULL) = (slot_date IS NULL)),
    ADD CONSTRAINT posts_cloud_cover_range
        CHECK (cloud_cover IS NULL OR cloud_cover BETWEEN 0 AND 100);

-- 1日の4枠をそろえる（Phase 2 のグリッド）ときに使う
CREATE INDEX idx_posts_user_slot_date
    ON posts (user_id, slot_date, time_slot);

-- 通知の設定（行が無いユーザーはすべてON）
CREATE TABLE notification_settings (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    time_slots BOOLEAN NOT NULL DEFAULT TRUE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
