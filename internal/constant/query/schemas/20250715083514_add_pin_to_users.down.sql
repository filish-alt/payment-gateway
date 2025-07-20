-- Remove PIN fields from users table
ALTER TABLE users DROP COLUMN pin_hash;
ALTER TABLE users DROP COLUMN pin_set_at;

