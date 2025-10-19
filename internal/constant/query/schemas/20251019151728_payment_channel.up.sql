CREATE TYPE public.payment_channel AS ENUM (
	'QR',
	'LINK',
	'WEB',
	'PUSH');