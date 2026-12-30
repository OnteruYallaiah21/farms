ALTER TABLE users
    ADD COLUMN email VARCHAR(254),
    ADD COLUMN must_change_password BOOLEAN NOT NULL DEFAULT FALSE;

UPDATE users
SET email = username || '@sri-renuka.local'
WHERE email IS NULL;

ALTER TABLE users
    ALTER COLUMN email SET NOT NULL;

CREATE UNIQUE INDEX users_email_lower_unique_idx ON users (lower(email));