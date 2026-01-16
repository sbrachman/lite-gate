-- Add client_key to environments
ALTER TABLE environments ADD COLUMN client_key VARCHAR(255);

-- Add hashing_attribute to flags
ALTER TABLE flags ADD COLUMN hashing_attribute VARCHAR(255) DEFAULT 'userId';

-- Enable pgcrypto for random bytes generation
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Backfill client_key for existing environments
UPDATE environments SET client_key = 'pk_' || key || '_' || encode(gen_random_bytes(24), 'hex');
