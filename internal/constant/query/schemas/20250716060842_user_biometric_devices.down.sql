-- 1. Drop the indexes
DROP INDEX IF EXISTS unique_active_user_device;
DROP INDEX IF EXISTS idx_user_biometric_devices_user_id;
DROP INDEX IF EXISTS idx_user_biometric_devices_device_id;
DROP INDEX IF EXISTS idx_user_biometric_devices_status;

-- 2. Drop the table
DROP TABLE IF EXISTS user_biometric_devices;