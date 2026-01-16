-- Remove hashing_attribute from flags
ALTER TABLE flags DROP COLUMN hashing_attribute;

-- Remove client_key from environments
ALTER TABLE environments DROP COLUMN client_key;
