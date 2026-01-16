-- Drop global unique constraint on key
ALTER TABLE projects DROP CONSTRAINT projects_key_key;

-- Add organization-scoped unique constraint
ALTER TABLE projects ADD CONSTRAINT projects_organization_id_key_key UNIQUE (organization_id, key);
