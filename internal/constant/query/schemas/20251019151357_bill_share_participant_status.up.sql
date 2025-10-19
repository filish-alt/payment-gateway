CREATE TYPE public.bill_share_participant_status AS ENUM (
	'PENDING',
	'PAID',
	'DECLINED',
	'PROCESSING');