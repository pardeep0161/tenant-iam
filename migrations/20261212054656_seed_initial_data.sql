-- +goose Up
-- +goose StatementBegin
INSERT INTO tenants (id, name, code, status) VALUES
    ('11111111-1111-1111-1111-111111111111', 'Acme Corp', 'acme', 'active'),
    ('22222222-2222-2222-2222-222222222222', 'Globex Inc', 'globex', 'active'),
    ('33333333-3333-3333-3333-333333333333', 'Suspended Org', 'suspended_org', 'suspended');

INSERT INTO permissions (id, code, description) VALUES
    ('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa1', 'user:create', 'Create or invite users in tenant'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa2', 'user:read', 'List and view tenant users'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa3', 'user:update', 'Update tenant user profile or status'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa4', 'user:delete', 'Remove user from tenant'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa5', 'role:create', 'Create custom roles in tenant'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa6', 'role:assign', 'Assign roles to users in tenant'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa7', 'permission:assign', 'Attach permissions to roles'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa8', 'audit:read', 'View tenant audit logs');

INSERT INTO roles (id, tenant_id, name, description) VALUES
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbb1', '11111111-1111-1111-1111-111111111111', 'admin', 'Full tenant administrator'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbb2', '11111111-1111-1111-1111-111111111111', 'viewer', 'Read-only tenant member'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbb3', '22222222-2222-2222-2222-222222222222', 'admin', 'Full tenant administrator'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbb4', '22222222-2222-2222-2222-222222222222', 'viewer', 'Read-only tenant member');

INSERT INTO role_permissions (role_id, permission_id)
SELECT 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbb1', id FROM permissions;

INSERT INTO role_permissions (role_id, permission_id)
SELECT 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbb3', id FROM permissions;

INSERT INTO role_permissions (role_id, permission_id) VALUES
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbb2', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa2'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbb4', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa2');

-- Password for both users: "Password123!"
INSERT INTO users (id, email, full_name, password_hash) VALUES
    ('cccccccc-cccc-cccc-cccc-ccccccccccc1', 'alice@acme.com', 'Alice Admin', '$2a$10$hz9usZkB6sdRJAcC8iBjo.ev/K2Cnkvrl.AswBw4quFnpo..b76s6'),
    ('cccccccc-cccc-cccc-cccc-ccccccccccc2', 'bob@globex.com', 'Bob Builder', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy');

INSERT INTO tenant_memberships (tenant_id, user_id, status) VALUES
    ('11111111-1111-1111-1111-111111111111', 'cccccccc-cccc-cccc-cccc-ccccccccccc1', 'active'),
    ('22222222-2222-2222-2222-222222222222', 'cccccccc-cccc-cccc-cccc-ccccccccccc1', 'active'),
    ('22222222-2222-2222-2222-222222222222', 'cccccccc-cccc-cccc-cccc-ccccccccccc2', 'active');

INSERT INTO user_tenant_roles (tenant_id, user_id, role_id) VALUES
    ('11111111-1111-1111-1111-111111111111', 'cccccccc-cccc-cccc-cccc-ccccccccccc1', 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbb1'),
    ('22222222-2222-2222-2222-222222222222', 'cccccccc-cccc-cccc-cccc-ccccccccccc1', 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbb4'),
    ('22222222-2222-2222-2222-222222222222', 'cccccccc-cccc-cccc-cccc-ccccccccccc2', 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbb3');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM user_tenant_roles;
DELETE FROM tenant_memberships;
DELETE FROM users WHERE email IN ('alice@acme.com', 'bob@globex.com');
DELETE FROM role_permissions;
DELETE FROM roles;
DELETE FROM permissions;
DELETE FROM tenants;
-- +goose StatementEnd
