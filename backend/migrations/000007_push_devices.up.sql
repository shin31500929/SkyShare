-- プッシュ通知を受け取る端末（Expoのプッシュトークン）
CREATE TABLE push_devices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token TEXT NOT NULL UNIQUE,
    platform VARCHAR(10) NOT NULL,
    -- 通知の時刻を決めるための現地のタイムゾーンと、おおよその位置（小数2桁 ≒ 1km）
    time_zone TEXT NOT NULL,
    latitude DOUBLE PRECISION,
    longitude DOUBLE PRECISION,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT push_devices_platform_check
        CHECK (platform IN ('ios', 'android')),
    CONSTRAINT push_devices_location_pair
        CHECK (
            (latitude IS NULL AND longitude IS NULL)
            OR (latitude BETWEEN -90 AND 90 AND longitude BETWEEN -180 AND 180)
        )
);

CREATE INDEX idx_push_devices_user_id ON push_devices (user_id);

-- 送った時間帯の通知（同じ人に同じ枠を2回送らないため）
CREATE TABLE notification_deliveries (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    time_slot VARCHAR(10) NOT NULL,
    slot_date DATE NOT NULL,
    sent_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (user_id, time_slot, slot_date),
    CONSTRAINT notification_deliveries_slot_check
        CHECK (time_slot IN ('morning', 'day', 'evening', 'night'))
);

CREATE INDEX idx_notification_deliveries_sent_at ON notification_deliveries (sent_at);
