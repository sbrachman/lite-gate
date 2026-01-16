-- Seed test data for development and testing
-- This migration creates a test user with email/password authentication

-- Create test user (password: password123)
-- Using bcrypt hash generated with cost 10
INSERT INTO users (id, email, name, password_hash, provider)
VALUES (
    'a0000000-0000-0000-0000-000000000001'::uuid,
    'test@example.com',
    'Test User',
    '$2a$10$KR6TjEWLXvpNIo2OMcm2ee/Ly/iFzDsUw8tpjD1H0.UJ234GMueYS',
    'email'
) ON CONFLICT (email) DO NOTHING;

-- Create test organization
INSERT INTO organizations (id, name, slug, is_personal)
VALUES (
    'b0000000-0000-0000-0000-000000000001'::uuid,
    'Test Organization',
    'test-org',
    false
) ON CONFLICT (slug) DO NOTHING;

-- Add test user as owner of test organization
INSERT INTO organization_members (organization_id, user_id, role)
VALUES (
    'b0000000-0000-0000-0000-000000000001'::uuid,
    'a0000000-0000-0000-0000-000000000001'::uuid,
    'owner'
) ON CONFLICT DO NOTHING;

-- Create demo project in test organization
INSERT INTO projects (id, organization_id, name, key)
VALUES (
    'c0000000-0000-0000-0000-000000000001'::uuid,
    'b0000000-0000-0000-0000-000000000001'::uuid,
    'Demo Project',
    'demo'
) ON CONFLICT (key) DO NOTHING;

-- Create development environment
INSERT INTO environments (project_id, key, name, color, sdk_key)
VALUES (
    'c0000000-0000-0000-0000-000000000001'::uuid,
    'development',
    'Development',
    '#10B981',
    'sdk_dev_' || SUBSTR(gen_random_uuid()::text, 1, 20)
) ON CONFLICT DO NOTHING;

-- Create production environment
INSERT INTO environments (project_id, key, name, color, sdk_key)
VALUES (
    'c0000000-0000-0000-0000-000000000001'::uuid,
    'production',
    'Production',
    '#EF4444',
    'sdk_prod_' || SUBSTR(gen_random_uuid()::text, 1, 20)
) ON CONFLICT DO NOTHING;
