-- Sign in with Apple is not supported. Restrict providers to Google and X.
ALTER TABLE auth_identities
    DROP CONSTRAINT auth_identities_provider_check;

ALTER TABLE auth_identities
    ADD CONSTRAINT auth_identities_provider_check
        CHECK (provider IN ('google', 'x'));
