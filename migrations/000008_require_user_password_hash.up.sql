-- Legacy users without credentials receive an invalid bcrypt value. This keeps
-- the account data while preventing authentication until a password-recovery
-- flow is available.
UPDATE users
SET password_hash = '!'
WHERE password_hash IS NULL;

ALTER TABLE users
ALTER COLUMN password_hash SET NOT NULL;
