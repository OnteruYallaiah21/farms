DROP INDEX IF EXISTS users_email_lower_unique_idx;

ALTER TABLE users
    DROP COLUMN IF EXISTS must_change_password,
    DROP COLUMN IF EXISTS email;