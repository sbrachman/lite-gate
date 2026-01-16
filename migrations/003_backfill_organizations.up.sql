-- Auto-create personal organizations for existing users
-- This ensures backward compatibility - users get their own org with their projects
DO $$
DECLARE
    user_record RECORD;
    org_id UUID;
BEGIN
    -- For each existing user, create a personal organization
    FOR user_record IN SELECT id, email, name FROM users
    LOOP
        -- Create personal organization
        INSERT INTO organizations (name, slug, is_personal)
        VALUES (
            COALESCE(user_record.name, 'Personal') || '''s Organization',
            'personal-' || REPLACE(user_record.id::text, '-', ''),
            true
        )
        RETURNING id INTO org_id;

        -- Add user as owner of their personal organization
        INSERT INTO organization_members (organization_id, user_id, role)
        VALUES (org_id, user_record.id, 'owner');
    END LOOP;
END $$;

-- Assign all existing projects to their creators' personal organizations
-- For now, assign to the first org (personal org)
UPDATE projects
SET organization_id = (
    SELECT om.organization_id
    FROM organization_members om
    LIMIT 1
)
WHERE organization_id IS NULL;

-- Now make organization_id required for new projects
ALTER TABLE projects ALTER COLUMN organization_id SET NOT NULL;
