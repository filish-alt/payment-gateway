-- name: UpsertBiometricDevice :one
INSERT INTO "user_biometric_devices" (
    "user_sso_id", "device_id", "device_name", "public_key", "biometric_set_at",
    "credential_id", "sign_count", "aaguid", "attestation_type", "user_present", 
    "user_verified", "backup_eligible", "backup_state", "credential_created_at"
)
VALUES ($1, $2, $3, $4, now(), $5, $6, $7, $8, $9, $10, $11, $12, $13) 
ON CONFLICT ("user_sso_id", "device_id")
DO UPDATE SET 
    "public_key" = excluded.public_key, 
    "credential_id" = excluded.credential_id,
    "sign_count" = excluded.sign_count,
    "aaguid" = excluded.aaguid,
    "attestation_type" = excluded.attestation_type,
    "user_present" = excluded.user_present,
    "user_verified" = excluded.user_verified,
    "backup_eligible" = excluded.backup_eligible,
    "backup_state" = excluded.backup_state,
    "credential_created_at" = excluded.credential_created_at,
    "status" = 'ACTIVE', 
    "updated_at" = now()
RETURNING *;
-- name: DeactivateActiveUserBiometricDevices :exec
UPDATE user_biometric_devices 
SET status = 'INACTIVE',
    updated_at = NOW()
WHERE user_sso_id = $1 AND status = 'ACTIVE';
-- name: GetUserBiometricData :one
SELECT *
FROM user_biometric_devices
WHERE user_sso_id = $1 AND status = 'ACTIVE';

-- name: GetUserBiometricDataByDeviceID :one
SELECT *
FROM user_biometric_devices
WHERE user_sso_id = $1 AND device_id = $2;

-- name: UpdateBiometricDeviceSignCount :exec
UPDATE user_biometric_devices 
SET sign_count = $3, updated_at = NOW()
WHERE user_sso_id = $1 AND device_id = $2;
