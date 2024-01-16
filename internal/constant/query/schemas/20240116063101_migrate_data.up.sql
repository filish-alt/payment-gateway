Update call_backs set locked_cb = CASE WHEN locked THEN 'YES' ELSE 'NO' END where true;

ALTER TABLE call_backs
DROP COLUMN locked;
