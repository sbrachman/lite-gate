-- Clean up test data

-- Delete environments for demo project
DELETE FROM environments
WHERE project_id = 'c0000000-0000-0000-0000-000000000001'::uuid;

-- Delete demo project
DELETE FROM projects
WHERE id = 'c0000000-0000-0000-0000-000000000001'::uuid;

-- Delete test user membership
DELETE FROM organization_members
WHERE organization_id = 'b0000000-0000-0000-0000-000000000001'::uuid;

-- Delete test organization
DELETE FROM organizations
WHERE id = 'b0000000-0000-0000-0000-000000000001'::uuid;

-- Delete test user
DELETE FROM users
WHERE id = 'a0000000-0000-0000-0000-000000000001'::uuid;
