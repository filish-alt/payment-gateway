-- Step 1: Drop the unique constraint from the column
ALTER TABLE "merchants"
DROP CONSTRAINT IF EXISTS "unique_TIN_number";

-- Step 2: Alter the column to allow NULL values
ALTER TABLE "merchants"
ALTER COLUMN "tin_number" DROP NOT NULL;