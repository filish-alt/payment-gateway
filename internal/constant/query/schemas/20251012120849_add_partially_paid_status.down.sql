
/*
ROLLBACK PROCEDURE (manual):
1. Ensure no records use 'PARTIALLY_PAID' status
2. Create new enum without 'PARTIALLY_PAID': 
   CREATE TYPE bill_share_status_new AS ENUM ('ACTIVE', 'COMPLETED', 'CANCELED');
3. Update table to use new enum:
   ALTER TABLE bill_shares ALTER COLUMN status TYPE bill_share_status_new USING status::text::bill_share_status_new;
4. Drop old enum:
   DROP TYPE bill_share_status;
5. Rename new enum:
   ALTER TYPE bill_share_status_new RENAME TO bill_share_status;
*/
