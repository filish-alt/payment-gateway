-- Add the "discount_id" column
ALTER TABLE payment_methods
ADD COLUMN "require_account" status_bool not null default 'NO';