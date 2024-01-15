ALTER TABLE call_backs
ADD COLUMN locked_cb boolean NOT NULL DEFAULT true;

Update call_backs set locked_cb = CASE WHEN locked = 'YES' THEN true ELSE no END where true;

ALTER TABLE call_backs
DROP COLUMN locked;

ALTER TABLE call_backs
RENAME COLUMN locked_cb TO locked;