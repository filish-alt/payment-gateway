CREATE TYPE public.payment_type AS ENUM (
	'ONETIME',
	'RECURRING',
	'BILLER',
	'CANCEL',
	'P2P',
	'TOPUP');