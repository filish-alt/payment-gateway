CREATE TABLE user_biometric_devices (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_sso_id VARCHAR NOT NULL,
  device_id VARCHAR NOT NULL,
  device_name VARCHAR(255) NOT NULL,        
  public_key TEXT NOT NULL,
  status status NOT NULL DEFAULT 'ACTIVE',
  biometric_set_at TIMESTAMPTZ NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT user_biometric_devices_sso_id_fkey 
    FOREIGN KEY (user_sso_id) REFERENCES users (sso_id) ON DELETE CASCADE
);

-- Unique active device per user
CREATE UNIQUE INDEX unique_active_user_device
ON user_biometric_devices (user_sso_id, status) 
WHERE status = 'ACTIVE';

-- Unique user device
CREATE UNIQUE INDEX unique_user_device
ON user_biometric_devices (user_sso_id, device_id);

-- Indexes for fast lookups
CREATE INDEX idx_user_biometric_devices_user_sso_id
ON user_biometric_devices (user_sso_id);

CREATE INDEX idx_user_biometric_devices_device_id
ON user_biometric_devices (device_id);

CREATE INDEX idx_user_biometric_devices_status
ON user_biometric_devices (status);