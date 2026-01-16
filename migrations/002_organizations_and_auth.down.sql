-- Drop indexes
DROP INDEX IF EXISTS idx_users_email;
DROP INDEX IF EXISTS idx_project_members_user;
DROP INDEX IF EXISTS idx_project_members_project;
DROP INDEX IF EXISTS idx_projects_organization;
DROP INDEX IF EXISTS idx_organization_members_user;
DROP INDEX IF EXISTS idx_organization_members_org;

-- Drop tables
DROP TABLE IF EXISTS project_members;
DROP TABLE IF EXISTS organization_members;

-- Remove organization_id from projects
ALTER TABLE projects DROP COLUMN IF EXISTS organization_id;

-- Drop organizations table
DROP TABLE IF EXISTS organizations;

-- Drop role types
DROP TYPE IF EXISTS project_role;
DROP TYPE IF EXISTS organization_role;

-- Remove password hash from users
ALTER TABLE users DROP COLUMN IF EXISTS password_hash;

-- Restore original provider constraints (note: manual data validation may be needed)
-- Adding back the original constraint assuming no NULL values exist
ALTER TABLE users ALTER COLUMN provider SET NOT NULL;
ALTER TABLE users ALTER COLUMN provider_id SET NOT NULL;
ALTER TABLE users ADD CONSTRAINT users_provider_provider_id_key UNIQUE (provider, provider_id);
