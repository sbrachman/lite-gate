-- Migration: Hash existing SDK keys
-- This migration converts plaintext SDK keys to SHA-256 hashes.
-- IMPORTANT: After running this migration, existing SDK keys will be invalidated.
-- Users must regenerate their SDK keys in the UI.

-- Note: PostgreSQL doesn't have a built-in SHA-256 function without pgcrypto.
-- We'll use encode/digest from pgcrypto if available, otherwise we mark keys
-- with a prefix indicating they need regeneration.

-- Check if pgcrypto extension is available and create it
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Update sdk_key column with hashed values
UPDATE environments
SET sdk_key = encode(digest(sdk_key, 'sha256'), 'hex')
WHERE sdk_key NOT LIKE 'hashed_%'
  AND length(sdk_key) > 0;

-- Update client_key column with hashed values
UPDATE environments
SET client_key = encode(digest(client_key, 'sha256'), 'hex')
WHERE client_key NOT LIKE 'hashed_%'
  AND length(client_key) > 0;

-- Add comment to document the change
COMMENT ON COLUMN environments.sdk_key IS 'SHA-256 hash of the SDK key. Raw key is only shown once at creation.';
COMMENT ON COLUMN environments.client_key IS 'SHA-256 hash of the client key. Raw key is only shown once at creation.';
