-- Create the short url table

CREATE TABLE IF NOT EXISTS short_urls(
    id         UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id    UUID   NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    short_code VARCHAR(20)  NOT NULL UNIQUE,
    original_url  TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ,
    status VARCHAR(20) NOT NULL DEFAULT 'active',

    CONSTRAINT chk_short_urls_status
        CHECK (status IN ('active', 'inactive', 'expired')),

    CONSTRAINT chk_short_urls_expiration
        CHECK (expires_at IS NULL OR expires_at > created_at)
)

