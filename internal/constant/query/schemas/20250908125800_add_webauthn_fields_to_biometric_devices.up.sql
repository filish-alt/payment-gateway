-- Add WebAuthn required fields to user_biometric_devices table

-- Add credential_id as the proper WebAuthn credential identifier
ALTER TABLE user_biometric_devices 
ADD COLUMN credential_id VARCHAR NOT NULL;

-- Add signature counter for replay attack prevention
ALTER TABLE user_biometric_devices 
ADD COLUMN sign_count INT NOT NULL DEFAULT 0 CHECK (sign_count >= 0);

-- Add AAGUID for authenticator identification
ALTER TABLE user_biometric_devices 
ADD COLUMN aaguid VARCHAR;

-- Add attestation type
ALTER TABLE user_biometric_devices 
ADD COLUMN attestation_type VARCHAR(50) NOT NULL DEFAULT 'none';

-- Add WebAuthn credential flags
ALTER TABLE user_biometric_devices 
ADD COLUMN user_present BOOLEAN NOT NULL DEFAULT true;

ALTER TABLE user_biometric_devices 
ADD COLUMN user_verified BOOLEAN NOT NULL DEFAULT true;

ALTER TABLE user_biometric_devices 
ADD COLUMN backup_eligible BOOLEAN NOT NULL DEFAULT false;

ALTER TABLE user_biometric_devices 
ADD COLUMN backup_state BOOLEAN NOT NULL DEFAULT false;

-- Add credential creation timestamp
ALTER TABLE user_biometric_devices 
ADD COLUMN credential_created_at TIMESTAMPTZ;

-- Create unique index on credential_id (WebAuthn spec requirement)
CREATE UNIQUE INDEX idx_user_biometric_devices_credential_id 
ON user_biometric_devices (credential_id);

-- Create index for sign_count lookups (for replay attack prevention)
CREATE INDEX idx_user_biometric_devices_sign_count 
ON user_biometric_devices (user_sso_id, sign_count);
