-- Drop QR payment tokens table
DROP INDEX IF EXISTS idx_qr_payment_tokens_expired_unused;
DROP INDEX IF EXISTS idx_qr_payment_tokens_client_ip;
DROP INDEX IF EXISTS idx_qr_payment_tokens_is_used;
DROP INDEX IF EXISTS idx_qr_payment_tokens_expires_at;
DROP INDEX IF EXISTS idx_qr_payment_tokens_jti;
DROP INDEX IF EXISTS idx_qr_payment_tokens_token_hash;
DROP INDEX IF EXISTS idx_qr_payment_tokens_qr_code_id;

DROP TABLE IF EXISTS qr_payment_tokens;

