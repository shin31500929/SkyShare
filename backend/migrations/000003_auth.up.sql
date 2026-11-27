-- OAuth provider identities
CREATE TABLE auth_identities (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider VARCHAR(20) NOT NULL,
    provider_user_id VARCHAR(255) NOT NULL,
    email TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT auth_identities_provider_check
        CHECK (provider IN ('google', 'apple', 'x')),

    CONSTRAINT auth_identities_provider_user_unique
        UNIQUE (provider, provider_user_id),

    CONSTRAINT auth_identities_user_provider_unique
        UNIQUE (user_id, provider)
);

CREATE INDEX idx_auth_identities_user_id
    ON auth_identities (user_id);


-- Refresh tokens
CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash BYTEA NOT NULL UNIQUE,
    family_id UUID NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    replaced_by_token_id UUID REFERENCES refresh_tokens(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT refresh_tokens_hash_length
        CHECK (octet_length(token_hash) = 32),

    CONSTRAINT refresh_tokens_expiry_check
        CHECK (expires_at > created_at)
);

CREATE INDEX idx_refresh_tokens_user_id
    ON refresh_tokens (user_id);

CREATE INDEX idx_refresh_tokens_family_id
    ON refresh_tokens (family_id);

CREATE INDEX idx_refresh_tokens_active
    ON refresh_tokens (token_hash, expires_at)
    WHERE revoked_at IS NULL;
