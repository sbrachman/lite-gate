-- Add password field to users (for email/password auth)
ALTER TABLE users
    ADD COLUMN password_hash VARCHAR(255),
    ALTER COLUMN provider DROP NOT NULL,
    ALTER COLUMN provider_id DROP NOT NULL;

-- Make provider/provider_id unique constraint conditional (only for non-null values)
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_provider_provider_id_key;
CREATE UNIQUE INDEX users_provider_provider_id_key
    ON users(provider, provider_id)
    WHERE provider IS NOT NULL AND provider_id IS NOT NULL;

-- Create organizations table as top-level tenant
CREATE TABLE organizations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(100) NOT NULL UNIQUE,
    is_personal BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Organization role enumeration
CREATE TYPE organization_role AS ENUM ('owner', 'admin', 'member');

-- Organization members junction table (many-to-many with roles)
CREATE TABLE organization_members (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role organization_role NOT NULL DEFAULT 'member',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(organization_id, user_id)
);

-- Add organization ownership to projects
ALTER TABLE projects
    ADD COLUMN organization_id UUID REFERENCES organizations(id) ON DELETE CASCADE;

-- Project role enumeration
CREATE TYPE project_role AS ENUM ('admin', 'editor', 'viewer');

-- Project members for explicit project-level permissions
CREATE TABLE project_members (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role project_role NOT NULL DEFAULT 'viewer',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(project_id, user_id)
);

-- Create indexes for query performance
CREATE INDEX idx_organization_members_org ON organization_members(organization_id);
CREATE INDEX idx_organization_members_user ON organization_members(user_id);
CREATE INDEX idx_projects_organization ON projects(organization_id);
CREATE INDEX idx_project_members_project ON project_members(project_id);
CREATE INDEX idx_project_members_user ON project_members(user_id);
CREATE INDEX idx_users_email ON users(email);
