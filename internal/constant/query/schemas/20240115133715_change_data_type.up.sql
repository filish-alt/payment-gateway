ALTER TABLE call_backs
ADD COLUMN locked_cb status_bool NOT NULL DEFAULT 'YES';

Update call_backs set locked_cb = CASE WHEN locked THEN 'YES' ELSE 'NO' END where true;

ALTER TABLE call_backs
DROP COLUMN locked;

ALTER TABLE call_backs
RENAME COLUMN locked_cb TO locked;