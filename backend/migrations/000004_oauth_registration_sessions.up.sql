CREATE TABLE oauth_registration_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    token_hash BYTEA NOT NULL UNIQUE,

    provider VARCHAR(20) NOT NULL,
    provider_user_id VARCHAR(255) NOT NULL,

    email TEXT,

    expires_at TIMESTAMPTZ NOT NULL,
    consumed_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT oauth_registration_sessions_provider_check
        CHECK (provider IN ('google', 'apple', 'x')),

    CONSTRAINT oauth_registration_sessions_provider_user_id_check
        CHECK (length(trim(provider_user_id)) > 0),

    CONSTRAINT oauth_registration_sessions_hash_length
        CHECK (octet_length(token_hash) = 32),

    CONSTRAINT oauth_registration_sessions_expiry_check
        CHECK (expires_at > created_at)
);

CREATE INDEX idx_oauth_registration_sessions_active
    ON oauth_registration_sessions (expires_at)
    WHERE consumed_at IS NULL;
