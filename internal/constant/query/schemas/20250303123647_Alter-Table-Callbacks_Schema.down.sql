ALTER TABLE call_backs DROP COLUMN merchant_id;
ALTER TABLE call_backs DROP COLUMN transaction_id;
ALTER TABLE call_backs DROP COLUMN payment_type;
ALTER TABLE call_backs DROP COLUMN payment_provider;
ALTER TABLE call_backs DROP COLUMN method;
ALTER TABLE call_backs DROP COLUMN last_response_code;
ALTER TABLE call_backs DROP COLUMN next_retry_at;