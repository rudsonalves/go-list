CREATE TABLE sessions (
    token_hash BYTEA PRIMARY KEY,
    user_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,

    CONSTRAINT sessions_user_id_fk
        FOREIGN KEY (user_id)
        REFERENCES users (id)
        ON DELETE CASCADE,
    CONSTRAINT sessions_expiration_after_creation
        CHECK (expires_at > created_at)
);

CREATE INDEX sessions_user_id_idx
ON sessions (user_id);

CREATE INDEX sessions_expires_at_idx
ON sessions (expires_at);
