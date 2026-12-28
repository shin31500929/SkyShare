DROP INDEX IF EXISTS idx_posts_map;

ALTER TABLE posts
    DROP CONSTRAINT IF EXISTS posts_map_location_check,
    DROP CONSTRAINT IF EXISTS posts_location_sharing_check,
    DROP COLUMN IF EXISTS map_longitude,
    DROP COLUMN IF EXISTS map_latitude,
    DROP COLUMN IF EXISTS location_sharing;
