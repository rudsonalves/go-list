ALTER TABLE users
ADD COLUMN password_hash TEXT;

ALTER TABLE users
ADD CONSTRAINT users_password_hash_not_blank
CHECK (
    password_hash IS NULL OR
    BTRIM(password_hash) <> ''
);
