CREATE TABLE public.user_biometric_devices (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	user_sso_id VARCHAR NOT NULL,
	device_id VARCHAR NOT NULL,
	device_name VARCHAR(255) NOT NULL,
	public_key TEXT NOT NULL,
	status public.status NOT NULL DEFAULT 'ACTIVE'::public.status,
	biometric_set_at TIMESTAMPTZ NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	credential_id VARCHAR NOT NULL,
	sign_count INT NOT NULL DEFAULT 0::INT8,
	aaguid VARCHAR NULL,
	attestation_type VARCHAR(50) NOT NULL DEFAULT 'none'::STRING,
	user_present BOOLEAN NOT NULL DEFAULT true,
	user_verified BOOLEAN NOT NULL DEFAULT true,
	backup_eligible BOOLEAN NOT NULL DEFAULT false,
	backup_state BOOLEAN NOT NULL DEFAULT false,
	credential_created_at TIMESTAMPTZ NULL,
	CONSTRAINT user_biometric_devices_sso_id_fkey FOREIGN KEY (user_sso_id) REFERENCES public.users(sso_id) ON DELETE CASCADE,
	CONSTRAINT check_sign_count CHECK (sign_count >= 0::INT8)
);

CREATE UNIQUE INDEX unique_active_user_device ON public.user_biometric_devices (user_sso_id ASC, status) WHERE status = 'ACTIVE'::public.status;
CREATE UNIQUE INDEX unique_user_device ON public.user_biometric_devices (user_sso_id ASC, device_id);
CREATE INDEX idx_user_biometric_devices_user_sso_id ON public.user_biometric_devices (user_sso_id);
CREATE INDEX idx_user_biometric_devices_device_id ON public.user_biometric_devices (device_id);
CREATE INDEX idx_user_biometric_devices_status ON public.user_biometric_devices (status);
CREATE UNIQUE INDEX idx_user_biometric_devices_credential_id ON public.user_biometric_devices (credential_id);
CREATE INDEX idx_user_biometric_devices_sign_count ON public.user_biometric_devices (user_sso_id ASC, sign_count);
