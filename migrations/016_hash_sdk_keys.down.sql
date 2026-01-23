-- Rollback migration: Hash SDK keys
-- WARNING: This migration cannot truly be rolled back because we cannot
-- recover the original plaintext keys from their hashes.
-- This will invalidate all SDK keys - users will need to regenerate them.

-- Remove comments
COMMENT ON COLUMN environments.sdk_key IS NULL;
COMMENT ON COLUMN environments.client_key IS NULL;

-- Note: We cannot restore the original plaintext keys from hashes.
-- Users will need to regenerate their SDK keys after this rollback.
