ALTER TABLE qr_codes 
  DROP CONSTRAINT IF EXISTS qr_codes_wallet_id_constraint;

DROP TABLE IF EXISTS qr_codes;

DROP TYPE IF EXISTS qr_codes_type;