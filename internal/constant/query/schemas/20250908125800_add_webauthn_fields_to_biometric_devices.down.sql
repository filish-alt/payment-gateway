-- Remove WebAuthn fields from user_biometric_devices table

-- Drop indexes first
DROP INDEX IF EXISTS idx_user_biometric_devices_credential_id;
DROP INDEX IF EXISTS idx_user_biometric_devices_sign_count;

-- Remove all WebAuthn specific columns
ALTER TABLE user_biometric_devices DROP COLUMN IF EXISTS credential_id;
ALTER TABLE user_biometric_devices DROP COLUMN IF EXISTS sign_count;
ALTER TABLE user_biometric_devices DROP COLUMN IF EXISTS aaguid;
ALTER TABLE user_biometric_devices DROP COLUMN IF EXISTS attestation_type;
ALTER TABLE user_biometric_devices DROP COLUMN IF EXISTS user_present;
ALTER TABLE user_biometric_devices DROP COLUMN IF EXISTS user_verified;
ALTER TABLE user_biometric_devices DROP COLUMN IF EXISTS backup_eligible;
ALTER TABLE user_biometric_devices DROP COLUMN IF EXISTS backup_state;
ALTER TABLE user_biometric_devices DROP COLUMN IF EXISTS credential_created_at;
