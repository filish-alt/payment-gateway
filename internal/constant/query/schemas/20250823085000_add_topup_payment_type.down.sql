-- Remove TOPUP payment type index
DROP INDEX IF EXISTS idx_payment_intents_topup_payer;

-- Note: Can't remove enum values in PostgreSQL/CockroachDB without recreating the type
-- This is a one-way migration for the enum value addition
