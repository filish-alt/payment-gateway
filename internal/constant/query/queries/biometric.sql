-- name: UpsertBiometricDevice :one
INSERT INTO "user_biometric_devices" ("user_sso_id", "device_id", "device_name", "public_key", "biometric_set_at")
VALUES ($1, $2, $3, $4, now()) ON CONFLICT ("user_sso_id", "device_id")
DO  
UPDATE SET "public_key" = excluded.public_key, "status" = 'ACTIVE', "updated_at" = now()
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