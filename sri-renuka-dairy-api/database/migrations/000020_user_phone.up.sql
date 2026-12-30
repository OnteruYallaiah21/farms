ALTER TABLE users
    ADD COLUMN phone VARCHAR(20);

COMMENT ON COLUMN users.phone IS 'Farm staff mobile contact (digits, optional on legacy rows)';