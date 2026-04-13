ALTER TABLE users
    ADD COLUMN email VARCHAR(255) UNIQUE NOT NULL DEFAULT '',
    DROP COLUMN username,
    DROP COLUMN password_hash;

ALTER TABLE users ALTER COLUMN email DROP DEFAULT;

CREATE TABLE auth_codes (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email       VARCHAR(255) NOT NULL,
    code        CHAR(6) NOT NULL,
    expires_at  TIMESTAMPTZ NOT NULL,
    used_at     TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX auth_codes_email_idx ON auth_codes (email, expires_at);

CREATE TABLE invites (
    token       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_by  UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    used_at     TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
