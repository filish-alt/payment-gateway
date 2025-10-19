CREATE TYPE public.call_back_statuses AS ENUM (
	'PROCESSING',
	'SUCCEEDED',
	'FAILED',
	'ARCHIVED');