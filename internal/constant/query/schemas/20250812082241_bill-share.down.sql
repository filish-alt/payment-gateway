-- Drop indexes first
DROP INDEX IF EXISTS idx_bill_share_participants_unique_user_per_share;
DROP INDEX IF EXISTS idx_bill_share_participants_deleted_at;
DROP INDEX IF EXISTS idx_bill_share_participants_status;
DROP INDEX IF EXISTS idx_bill_share_participants_share_id;
DROP INDEX IF EXISTS idx_bill_share_participants_user_sso_id;

DROP INDEX IF EXISTS idx_bill_shares_deleted_at;
DROP INDEX IF EXISTS idx_bill_shares_created_at;
DROP INDEX IF EXISTS idx_bill_shares_status;
DROP INDEX IF EXISTS idx_bill_shares_payer_id;

-- Drop tables (participants first due to foreign key constraint)
DROP TABLE IF EXISTS bill_share_participants;
DROP TABLE IF EXISTS bill_shares;

-- Drop custom types
DROP TYPE IF EXISTS bill_share_participant_status;
DROP TYPE IF EXISTS bill_share_status;
DROP TYPE IF EXISTS bill_share_type;

-- Note: Cannot remove enum values from payment_status as PostgreSQL doesn't support it
-- The values 'CANCELED' and 'DECLINED' will remain in the payment_status enum
-- This is a known limitation of PostgreSQL enum types
