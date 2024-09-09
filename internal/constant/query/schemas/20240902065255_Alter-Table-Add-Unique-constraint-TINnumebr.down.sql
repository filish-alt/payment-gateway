-- Step 1: Drop the unique index on tin_number for non-deleted merchants
DROP INDEX IF EXISTS unique_TIN_number_not_deleted;

-- Step 2: Alter the column to allow NULL values
ALTER TABLE "merchants"
ALTER COLUMN "tin_number" DROP NOT NULL;