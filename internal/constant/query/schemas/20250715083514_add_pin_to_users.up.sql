-- Add PIN fields to users table
ALTER TABLE users ADD COLUMN pin_hash STRING NULL;
ALTER TABLE users ADD COLUMN pin_set_at TIMESTAMPTZ NULL;
