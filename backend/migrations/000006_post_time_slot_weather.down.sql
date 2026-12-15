DROP TABLE IF EXISTS notification_settings;

DROP INDEX IF EXISTS idx_posts_user_slot_date;

ALTER TABLE posts
    DROP CONSTRAINT IF EXISTS posts_cloud_cover_range,
    DROP CONSTRAINT IF EXISTS posts_time_slot_date_pair,
    DROP CONSTRAINT IF EXISTS posts_time_slot_check,
    DROP COLUMN IF EXISTS cloud_cover,
    DROP COLUMN IF EXISTS temperature_c,
    DROP COLUMN IF EXISTS weather_code,
    DROP COLUMN IF EXISTS sunset_at,
    DROP COLUMN IF EXISTS sunrise_at,
    DROP COLUMN IF EXISTS time_zone,
    DROP COLUMN IF EXISTS slot_date,
    DROP COLUMN IF EXISTS time_slot;
