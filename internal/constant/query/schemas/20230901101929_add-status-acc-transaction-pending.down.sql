-- Down migration to remove 'ACC_TX_PENDING'
ALTER TYPE "payment_status" DROP VALUE 'ACC_TX_PENDING';