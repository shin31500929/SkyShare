-- 1枚の画像を複数の投稿に使えないようにする
CREATE UNIQUE INDEX IF NOT EXISTS idx_posts_image_key
    ON posts (image_key);

-- タイムラインのページング（created_at, id の順）用
CREATE INDEX IF NOT EXISTS idx_posts_created_at_id
    ON posts (created_at DESC, id DESC);
