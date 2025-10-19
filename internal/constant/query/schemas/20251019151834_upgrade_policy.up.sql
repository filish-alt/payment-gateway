CREATE TYPE public.upgrade_policy AS ENUM (
	'CANCELED',
	'OVERWRITE',
	'ADDED');