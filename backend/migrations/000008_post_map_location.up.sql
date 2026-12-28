-- 同じ空の下マップ：投稿の位置をほかの人にどこまで見せるか
-- 既存の投稿は「正確な位置は自分にだけ表示」と案内していたので、地図には出さない（private）
ALTER TABLE posts
    ADD COLUMN location_sharing VARCHAR(12) NOT NULL DEFAULT 'private',
    -- 地図に出す位置。approximate なら約1km以内でずらした位置、exact なら撮影した位置
    ADD COLUMN map_latitude DOUBLE PRECISION,
    ADD COLUMN map_longitude DOUBLE PRECISION,
    ADD CONSTRAINT posts_location_sharing_check
        CHECK (location_sharing IN ('private', 'approximate', 'exact')),
    ADD CONSTRAINT posts_map_location_check
        CHECK (
            (location_sharing = 'private' AND map_latitude IS NULL AND map_longitude IS NULL)
            OR
            (location_sharing <> 'private'
             AND map_latitude IS NOT NULL AND map_longitude IS NOT NULL
             AND map_latitude BETWEEN -90 AND 90
             AND map_longitude BETWEEN -180 AND 180)
        );

CREATE INDEX idx_posts_map
    ON posts (created_at DESC)
    WHERE map_latitude IS NOT NULL;
