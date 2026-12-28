-- おすそわけ通知（相互フォローの人の投稿のお知らせ）を受け取るか
ALTER TABLE notification_settings
    ADD COLUMN osusowake BOOLEAN NOT NULL DEFAULT TRUE;
