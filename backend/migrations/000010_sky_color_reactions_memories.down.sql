DELETE FROM notification_deliveries WHERE time_slot = 'memory';
ALTER TABLE notification_deliveries
    DROP CONSTRAINT notification_deliveries_slot_check,
    ADD CONSTRAINT notification_deliveries_slot_check
        CHECK (time_slot IN ('morning', 'day', 'evening', 'night'));

ALTER TABLE notification_settings
    DROP COLUMN quiet_hours,
    DROP COLUMN memories;

DROP TABLE post_reactions;

DROP INDEX idx_posts_slot_date;

ALTER TABLE posts
    DROP CONSTRAINT posts_sky_color_format,
    DROP COLUMN sky_color;
