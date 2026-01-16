-- Drop organization-scoped unique constraint
ALTER TABLE projects DROP CONSTRAINT projects_organization_id_key_key;

-- Restore global unique constraint
-- Note: This might fail if duplicate keys exist across organizations
ALTER TABLE projects ADD CONSTRAINT projects_key_key UNIQUE (key);
