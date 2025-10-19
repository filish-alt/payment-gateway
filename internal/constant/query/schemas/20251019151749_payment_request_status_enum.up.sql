CREATE TYPE public.payment_request_status_enum AS ENUM (
	'PENDING',
	'ACCEPTED',
	'DECLINED',
	'PAID',
	'EXPIRED',
	'CANCELED',
	'FAILED');