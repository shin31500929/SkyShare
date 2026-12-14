-- No schema changes in migration 000002.
-- This version was released empty; the auth tables (auth_identities / refresh_tokens)
-- live in 000003_auth.up.sql. Keep this file so that databases that have already
-- recorded version 2 stay consistent with the migration history.
SELECT 1;
