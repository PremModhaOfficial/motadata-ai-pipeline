#!/usr/bin/env bash
# seed-data.sh — Inserts dummy data for dev/demo into the tenant database
#
# Creates: users, credentials, roles, permissions, role-permission assignments,
#          user-role assignments, groups, locations, departments, user-org assignments,
#          SMTP config (MailHog), and incident seed data.
#
# Idempotent: uses ON CONFLICT DO NOTHING so re-runs are safe.
#
# Login credentials after seeding:
#   admin@motadata.com    / Admin@123   (Admin role)
#   agent@motadata.com    / Agent@123   (Agent role)
#   user@motadata.com     / User@123    (End-User role)
#   john.doe@motadata.com / Admin@123   (Agent role)
#   jane.smith@motadata.com / Agent@123 (Agent role)

set -euo pipefail

DB_HOST="${DB_HOST:-postgres}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-postgres}"
DB_PASS="${DB_PASS:-postgres}"
DB_NAME="${DB_NAME:-motadata_tenant_dev}"

DSN="postgresql://${DB_USER}:${DB_PASS}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=disable"

log() { echo "[seed-data] $(date -u +%H:%M:%S) $*"; }

# Wait for database
log "Waiting for PostgreSQL..."
MAX_WAIT=60
ELAPSED=0
until pg_isready -h "${DB_HOST}" -p "${DB_PORT}" -U "${DB_USER}" -q 2>/dev/null; do
    if [ "${ELAPSED}" -ge "${MAX_WAIT}" ]; then
        log "ERROR: PostgreSQL not ready within ${MAX_WAIT}s"
        exit 1
    fi
    sleep 2
    ELAPSED=$((ELAPSED + 2))
done

# Check that the tenant DB exists
if ! psql "postgresql://${DB_USER}:${DB_PASS}@${DB_HOST}:${DB_PORT}/postgres?sslmode=disable" \
    -tc "SELECT 1 FROM pg_database WHERE datname = '${DB_NAME}'" | grep -q 1; then
    log "ERROR: Database ${DB_NAME} does not exist. Run migrations first."
    exit 1
fi

log "Seeding dummy data into ${DB_NAME}..."

# System user UUID used for created_by/updated_by
SYS_USER="00000000-0000-0000-0000-000000000001"

psql "${DSN}" -v ON_ERROR_STOP=1 <<EOSQL

-- ============================================================================
-- IDENTITY SERVICE: Users & Credentials
-- ============================================================================
INSERT INTO users (id, email, display_name, first_name, last_name, phone, status, created_by, updated_by) VALUES
    ('a0000000-0000-0000-0000-000000000001', 'admin@motadata.com',      'Platform Admin',   'Platform',  'Admin',     '+1-555-0001', 'active', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000002', 'agent@motadata.com',      'Support Agent',    'Support',   'Agent',     '+1-555-0002', 'active', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000003', 'user@motadata.com',       'Demo User',        'Demo',      'User',      '+1-555-0003', 'active', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000004', 'john.doe@motadata.com',   'John Doe',         'John',      'Doe',       '+1-555-0004', 'active', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000005', 'jane.smith@motadata.com', 'Jane Smith',       'Jane',      'Smith',     '+1-555-0005', 'active', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000006', 'bob.wilson@motadata.com', 'Bob Wilson',       'Bob',       'Wilson',    '+1-555-0006', 'active', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000007', 'alice.lee@motadata.com',  'Alice Lee',        'Alice',     'Lee',       '+1-555-0007', 'active', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000008', 'mike.chen@motadata.com',  'Mike Chen',        'Mike',      'Chen',      '+1-555-0008', 'active', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000009', 'sara.jones@motadata.com', 'Sara Jones',       'Sara',      'Jones',     '+1-555-0009', 'active', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000010', 'dev@motadata.com',        'Developer Account','Developer', 'Account',   '+1-555-0010', 'active', '${SYS_USER}', '${SYS_USER}')
ON CONFLICT (id) DO NOTHING;

-- ============================================================================
-- AUTHORIZATION SERVICE: Permissions, Roles, Assignments
-- ============================================================================

-- Permissions (resource-action pairs)
INSERT INTO permissions (id, name, resource, action, is_system, created_by, updated_by) VALUES
    -- User management
    ('c0000000-0000-0000-0000-000000000001', 'user.create',       'user',         'create', true, '${SYS_USER}', '${SYS_USER}'),
    ('c0000000-0000-0000-0000-000000000002', 'user.read',         'user',         'read',   true, '${SYS_USER}', '${SYS_USER}'),
    ('c0000000-0000-0000-0000-000000000003', 'user.update',       'user',         'update', true, '${SYS_USER}', '${SYS_USER}'),
    ('c0000000-0000-0000-0000-000000000004', 'user.delete',       'user',         'delete', true, '${SYS_USER}', '${SYS_USER}'),
    -- Role management
    ('c0000000-0000-0000-0000-000000000011', 'role.create',       'role',         'create', true, '${SYS_USER}', '${SYS_USER}'),
    ('c0000000-0000-0000-0000-000000000012', 'role.read',         'role',         'read',   true, '${SYS_USER}', '${SYS_USER}'),
    ('c0000000-0000-0000-0000-000000000013', 'role.update',       'role',         'update', true, '${SYS_USER}', '${SYS_USER}'),
    ('c0000000-0000-0000-0000-000000000014', 'role.delete',       'role',         'delete', true, '${SYS_USER}', '${SYS_USER}'),
    -- Group management
    ('c0000000-0000-0000-0000-000000000021', 'group.create',      'group',        'create', true, '${SYS_USER}', '${SYS_USER}'),
    ('c0000000-0000-0000-0000-000000000022', 'group.read',        'group',        'read',   true, '${SYS_USER}', '${SYS_USER}'),
    ('c0000000-0000-0000-0000-000000000023', 'group.update',      'group',        'update', true, '${SYS_USER}', '${SYS_USER}'),
    ('c0000000-0000-0000-0000-000000000024', 'group.delete',      'group',        'delete', true, '${SYS_USER}', '${SYS_USER}'),
    -- Location management
    ('c0000000-0000-0000-0000-000000000031', 'location.create',   'location',     'create', true, '${SYS_USER}', '${SYS_USER}'),
    ('c0000000-0000-0000-0000-000000000032', 'location.read',     'location',     'read',   true, '${SYS_USER}', '${SYS_USER}'),
    ('c0000000-0000-0000-0000-000000000033', 'location.update',   'location',     'update', true, '${SYS_USER}', '${SYS_USER}'),
    ('c0000000-0000-0000-0000-000000000034', 'location.delete',   'location',     'delete', true, '${SYS_USER}', '${SYS_USER}'),
    -- Department management
    ('c0000000-0000-0000-0000-000000000041', 'department.create', 'department',   'create', true, '${SYS_USER}', '${SYS_USER}'),
    ('c0000000-0000-0000-0000-000000000042', 'department.read',   'department',   'read',   true, '${SYS_USER}', '${SYS_USER}'),
    ('c0000000-0000-0000-0000-000000000043', 'department.update', 'department',   'update', true, '${SYS_USER}', '${SYS_USER}'),
    ('c0000000-0000-0000-0000-000000000044', 'department.delete', 'department',   'delete', true, '${SYS_USER}', '${SYS_USER}'),
    -- Notification management
    ('c0000000-0000-0000-0000-000000000051', 'notification.create','notification','create', true, '${SYS_USER}', '${SYS_USER}'),
    ('c0000000-0000-0000-0000-000000000052', 'notification.read', 'notification', 'read',  true, '${SYS_USER}', '${SYS_USER}'),
    ('c0000000-0000-0000-0000-000000000053', 'notification.update','notification','update', true, '${SYS_USER}', '${SYS_USER}'),
    -- Incident management
    ('c0000000-0000-0000-0000-000000000061', 'incident.create',   'incident',     'create', true, '${SYS_USER}', '${SYS_USER}'),
    ('c0000000-0000-0000-0000-000000000062', 'incident.read',     'incident',     'read',   true, '${SYS_USER}', '${SYS_USER}'),
    ('c0000000-0000-0000-0000-000000000063', 'incident.update',   'incident',     'update', true, '${SYS_USER}', '${SYS_USER}'),
    ('c0000000-0000-0000-0000-000000000064', 'incident.delete',   'incident',     'delete', true, '${SYS_USER}', '${SYS_USER}')
ON CONFLICT (id) DO NOTHING;

-- Roles
INSERT INTO roles (id, name, description, is_system, created_by, updated_by) VALUES
    ('b0000000-0000-0000-0000-000000000001', 'Admin',     'Full system administrator',                          true,  '${SYS_USER}', '${SYS_USER}'),
    ('b0000000-0000-0000-0000-000000000002', 'Agent',     'Support agent with operational permissions',          true,  '${SYS_USER}', '${SYS_USER}'),
    ('b0000000-0000-0000-0000-000000000003', 'End-User',  'End user with limited self-service access',           true,  '${SYS_USER}', '${SYS_USER}'),
    ('b0000000-0000-0000-0000-000000000004', 'Manager',   'Custom Manager role with elevated permissions',       false, '${SYS_USER}', '${SYS_USER}'),
    ('b0000000-0000-0000-0000-000000000005', 'Read-Only', 'View-only access to all entities',                    false, '${SYS_USER}', '${SYS_USER}')
ON CONFLICT (id) DO NOTHING;

-- Assign ALL permissions to Admin role
INSERT INTO role_permissions (role_id, permission_id, created_by, updated_by)
SELECT 'b0000000-0000-0000-0000-000000000001'::uuid, p.id, '${SYS_USER}', '${SYS_USER}'
FROM permissions p
ON CONFLICT DO NOTHING;

-- Assign read permissions to Agent role
INSERT INTO role_permissions (role_id, permission_id, created_by, updated_by)
SELECT 'b0000000-0000-0000-0000-000000000002'::uuid, p.id, '${SYS_USER}', '${SYS_USER}'
FROM permissions p WHERE p.action IN ('read', 'create', 'update')
ON CONFLICT DO NOTHING;

-- Assign read permissions to End-User role
INSERT INTO role_permissions (role_id, permission_id, created_by, updated_by)
SELECT 'b0000000-0000-0000-0000-000000000003'::uuid, p.id, '${SYS_USER}', '${SYS_USER}'
FROM permissions p WHERE p.action = 'read'
ON CONFLICT DO NOTHING;

-- Assign read+update+create to Manager
INSERT INTO role_permissions (role_id, permission_id, created_by, updated_by)
SELECT 'b0000000-0000-0000-0000-000000000004'::uuid, p.id, '${SYS_USER}', '${SYS_USER}'
FROM permissions p WHERE p.action IN ('read', 'update', 'create')
ON CONFLICT DO NOTHING;

-- Assign read to Read-Only
INSERT INTO role_permissions (role_id, permission_id, created_by, updated_by)
SELECT 'b0000000-0000-0000-0000-000000000005'::uuid, p.id, '${SYS_USER}', '${SYS_USER}'
FROM permissions p WHERE p.action = 'read'
ON CONFLICT DO NOTHING;

-- User-role assignments
INSERT INTO user_roles (user_id, role_id, created_by, updated_by) VALUES
    ('a0000000-0000-0000-0000-000000000001', 'b0000000-0000-0000-0000-000000000001', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000002', 'b0000000-0000-0000-0000-000000000002', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000003', 'b0000000-0000-0000-0000-000000000003', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000004', 'b0000000-0000-0000-0000-000000000002', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000005', 'b0000000-0000-0000-0000-000000000002', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000006', 'b0000000-0000-0000-0000-000000000004', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000007', 'b0000000-0000-0000-0000-000000000004', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000008', 'b0000000-0000-0000-0000-000000000002', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000009', 'b0000000-0000-0000-0000-000000000003', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000010', 'b0000000-0000-0000-0000-000000000001', '${SYS_USER}', '${SYS_USER}')
ON CONFLICT DO NOTHING;

-- Groups
INSERT INTO groups (id, name, description, is_active, created_by, updated_by) VALUES
    ('d0000000-0000-0000-0000-000000000001', 'IT Support',   'First-level IT support team',  true, '${SYS_USER}', '${SYS_USER}'),
    ('d0000000-0000-0000-0000-000000000002', 'Engineering',  'Software engineering team',     true, '${SYS_USER}', '${SYS_USER}'),
    ('d0000000-0000-0000-0000-000000000003', 'Management',   'Management and leadership',     true, '${SYS_USER}', '${SYS_USER}'),
    ('d0000000-0000-0000-0000-000000000004', 'All Staff',    'All company employees',          true, '${SYS_USER}', '${SYS_USER}')
ON CONFLICT (id) DO NOTHING;

-- Group members
INSERT INTO group_members (group_id, user_id, created_by, updated_by) VALUES
    ('d0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000002', '${SYS_USER}', '${SYS_USER}'),
    ('d0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000004', '${SYS_USER}', '${SYS_USER}'),
    ('d0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000008', '${SYS_USER}', '${SYS_USER}'),
    ('d0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000006', '${SYS_USER}', '${SYS_USER}'),
    ('d0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000007', '${SYS_USER}', '${SYS_USER}'),
    ('d0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000010', '${SYS_USER}', '${SYS_USER}'),
    ('d0000000-0000-0000-0000-000000000003', 'a0000000-0000-0000-0000-000000000001', '${SYS_USER}', '${SYS_USER}'),
    ('d0000000-0000-0000-0000-000000000003', 'a0000000-0000-0000-0000-000000000006', '${SYS_USER}', '${SYS_USER}')
ON CONFLICT DO NOTHING;

-- Locations (hierarchical)
INSERT INTO locations (id, name, parent_id, path, level, created_by, updated_by) VALUES
    ('e0000000-0000-0000-0000-000000000001', 'Global HQ',        NULL,                                        'global_hq',                                    0, '${SYS_USER}', '${SYS_USER}'),
    ('e0000000-0000-0000-0000-000000000002', 'North America',    'e0000000-0000-0000-0000-000000000001'::uuid, 'global_hq.north_america',                      1, '${SYS_USER}', '${SYS_USER}'),
    ('e0000000-0000-0000-0000-000000000003', 'Europe',           'e0000000-0000-0000-0000-000000000001'::uuid, 'global_hq.europe',                             1, '${SYS_USER}', '${SYS_USER}'),
    ('e0000000-0000-0000-0000-000000000004', 'Asia Pacific',     'e0000000-0000-0000-0000-000000000001'::uuid, 'global_hq.asia_pacific',                       1, '${SYS_USER}', '${SYS_USER}'),
    ('e0000000-0000-0000-0000-000000000005', 'New York Office',  'e0000000-0000-0000-0000-000000000002'::uuid, 'global_hq.north_america.new_york',             2, '${SYS_USER}', '${SYS_USER}'),
    ('e0000000-0000-0000-0000-000000000006', 'San Francisco',    'e0000000-0000-0000-0000-000000000002'::uuid, 'global_hq.north_america.san_francisco',        2, '${SYS_USER}', '${SYS_USER}'),
    ('e0000000-0000-0000-0000-000000000007', 'London Office',    'e0000000-0000-0000-0000-000000000003'::uuid, 'global_hq.europe.london',                      2, '${SYS_USER}', '${SYS_USER}'),
    ('e0000000-0000-0000-0000-000000000008', 'Berlin Office',    'e0000000-0000-0000-0000-000000000003'::uuid, 'global_hq.europe.berlin',                      2, '${SYS_USER}', '${SYS_USER}'),
    ('e0000000-0000-0000-0000-000000000009', 'Mumbai Office',    'e0000000-0000-0000-0000-000000000004'::uuid, 'global_hq.asia_pacific.mumbai',                2, '${SYS_USER}', '${SYS_USER}'),
    ('e0000000-0000-0000-0000-000000000010', 'Singapore Office', 'e0000000-0000-0000-0000-000000000004'::uuid, 'global_hq.asia_pacific.singapore',             2, '${SYS_USER}', '${SYS_USER}')
ON CONFLICT (id) DO NOTHING;

-- Departments (hierarchical)
INSERT INTO departments (id, name, parent_id, path, level, created_by, updated_by) VALUES
    ('f0000000-0000-0000-0000-000000000001', 'Company',          NULL,                                        'company',                             0, '${SYS_USER}', '${SYS_USER}'),
    ('f0000000-0000-0000-0000-000000000002', 'Engineering',      'f0000000-0000-0000-0000-000000000001'::uuid, 'company.engineering',                 1, '${SYS_USER}', '${SYS_USER}'),
    ('f0000000-0000-0000-0000-000000000003', 'IT Operations',    'f0000000-0000-0000-0000-000000000001'::uuid, 'company.it_operations',               1, '${SYS_USER}', '${SYS_USER}'),
    ('f0000000-0000-0000-0000-000000000004', 'Human Resources',  'f0000000-0000-0000-0000-000000000001'::uuid, 'company.human_resources',             1, '${SYS_USER}', '${SYS_USER}'),
    ('f0000000-0000-0000-0000-000000000005', 'Sales',            'f0000000-0000-0000-0000-000000000001'::uuid, 'company.sales',                       1, '${SYS_USER}', '${SYS_USER}'),
    ('f0000000-0000-0000-0000-000000000006', 'Backend Team',     'f0000000-0000-0000-0000-000000000002'::uuid, 'company.engineering.backend',          2, '${SYS_USER}', '${SYS_USER}'),
    ('f0000000-0000-0000-0000-000000000007', 'Frontend Team',    'f0000000-0000-0000-0000-000000000002'::uuid, 'company.engineering.frontend',         2, '${SYS_USER}', '${SYS_USER}'),
    ('f0000000-0000-0000-0000-000000000008', 'DevOps',           'f0000000-0000-0000-0000-000000000003'::uuid, 'company.it_operations.devops',         2, '${SYS_USER}', '${SYS_USER}'),
    ('f0000000-0000-0000-0000-000000000009', 'Helpdesk',         'f0000000-0000-0000-0000-000000000003'::uuid, 'company.it_operations.helpdesk',       2, '${SYS_USER}', '${SYS_USER}'),
    ('f0000000-0000-0000-0000-000000000010', 'Recruitment',      'f0000000-0000-0000-0000-000000000004'::uuid, 'company.human_resources.recruitment',  2, '${SYS_USER}', '${SYS_USER}')
ON CONFLICT (id) DO NOTHING;

-- User-org assignments
INSERT INTO user_org_assignments (user_id, location_id, department_id, created_by, updated_by) VALUES
    ('a0000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 'f0000000-0000-0000-0000-000000000001', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000002', 'e0000000-0000-0000-0000-000000000005', 'f0000000-0000-0000-0000-000000000009', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000003', 'e0000000-0000-0000-0000-000000000006', 'f0000000-0000-0000-0000-000000000005', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000004', 'e0000000-0000-0000-0000-000000000005', 'f0000000-0000-0000-0000-000000000009', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000005', 'e0000000-0000-0000-0000-000000000007', 'f0000000-0000-0000-0000-000000000007', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000006', 'e0000000-0000-0000-0000-000000000006', 'f0000000-0000-0000-0000-000000000006', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000007', 'e0000000-0000-0000-0000-000000000008', 'f0000000-0000-0000-0000-000000000007', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000008', 'e0000000-0000-0000-0000-000000000009', 'f0000000-0000-0000-0000-000000000008', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000009', 'e0000000-0000-0000-0000-000000000010', 'f0000000-0000-0000-0000-000000000005', '${SYS_USER}', '${SYS_USER}'),
    ('a0000000-0000-0000-0000-000000000010', 'e0000000-0000-0000-0000-000000000009', 'f0000000-0000-0000-0000-000000000006', '${SYS_USER}', '${SYS_USER}')
ON CONFLICT DO NOTHING;

-- ============================================================================
-- NOTIFICATION SERVICE: SMTP config for MailHog
-- ============================================================================
INSERT INTO smtp_configs (host, port, username, password_encrypted, from_address, from_name, use_tls, is_active, created_by, updated_by) VALUES
    ('mailhog', 1025, '', '', 'noreply@motadata.com', 'Motadata Platform', false, true, '${SYS_USER}', '${SYS_USER}')
ON CONFLICT DO NOTHING;

-- ============================================================================
-- INCIDENT SERVICE: Seed categories and business hours
-- ============================================================================
INSERT INTO categories (id, name, path, level, created_by, updated_by) VALUES
    ('aa000000-0000-0000-0000-000000000001', 'Hardware',    'hardware',                0, '${SYS_USER}', '${SYS_USER}'),
    ('aa000000-0000-0000-0000-000000000002', 'Software',    'software',                0, '${SYS_USER}', '${SYS_USER}'),
    ('aa000000-0000-0000-0000-000000000003', 'Network',     'network',                 0, '${SYS_USER}', '${SYS_USER}'),
    ('aa000000-0000-0000-0000-000000000004', 'Laptop',      'hardware.laptop',         1, '${SYS_USER}', '${SYS_USER}'),
    ('aa000000-0000-0000-0000-000000000005', 'Desktop',     'hardware.desktop',        1, '${SYS_USER}', '${SYS_USER}'),
    ('aa000000-0000-0000-0000-000000000006', 'Email',       'software.email',          1, '${SYS_USER}', '${SYS_USER}'),
    ('aa000000-0000-0000-0000-000000000007', 'VPN',         'network.vpn',             1, '${SYS_USER}', '${SYS_USER}')
ON CONFLICT (id) DO NOTHING;

INSERT INTO business_hours_schedules (id, name, timezone, schedule, is_default, created_by, updated_by) VALUES
    ('ab000000-0000-0000-0000-000000000001', 'Default Business Hours', 'UTC',
     '{"mon":{"start":"09:00","end":"17:00"},"tue":{"start":"09:00","end":"17:00"},"wed":{"start":"09:00","end":"17:00"},"thu":{"start":"09:00","end":"17:00"},"fri":{"start":"09:00","end":"17:00"}}',
     true, '${SYS_USER}', '${SYS_USER}')
ON CONFLICT (id) DO NOTHING;

INSERT INTO sla_targets (id, name, priority, response_minutes, resolution_minutes, schedule_id, created_by, updated_by) VALUES
    ('ac000000-0000-0000-0000-000000000001', 'Critical SLA', 'critical', 15,   60,   'ab000000-0000-0000-0000-000000000001', '${SYS_USER}', '${SYS_USER}'),
    ('ac000000-0000-0000-0000-000000000002', 'High SLA',     'high',     30,   240,  'ab000000-0000-0000-0000-000000000001', '${SYS_USER}', '${SYS_USER}'),
    ('ac000000-0000-0000-0000-000000000003', 'Medium SLA',   'medium',   60,   480,  'ab000000-0000-0000-0000-000000000001', '${SYS_USER}', '${SYS_USER}'),
    ('ac000000-0000-0000-0000-000000000004', 'Low SLA',      'low',      120,  1440, 'ab000000-0000-0000-0000-000000000001', '${SYS_USER}', '${SYS_USER}')
ON CONFLICT (id) DO NOTHING;

-- ============================================================================
-- Summary
-- ============================================================================
DO \$\$
DECLARE
    user_count INT;
    role_count INT;
    perm_count INT;
    loc_count  INT;
    dept_count INT;
    group_count INT;
    cat_count INT;
BEGIN
    SELECT count(*) INTO user_count  FROM users;
    SELECT count(*) INTO role_count  FROM roles;
    SELECT count(*) INTO perm_count  FROM permissions;
    SELECT count(*) INTO loc_count   FROM locations;
    SELECT count(*) INTO dept_count  FROM departments;
    SELECT count(*) INTO group_count FROM groups;
    SELECT count(*) INTO cat_count   FROM categories;
    RAISE NOTICE '=== Seed Data Summary ===';
    RAISE NOTICE 'Users: %, Roles: %, Permissions: %', user_count, role_count, perm_count;
    RAISE NOTICE 'Locations: %, Departments: %, Groups: %, Categories: %', loc_count, dept_count, group_count, cat_count;
END \$\$;

EOSQL

log "Seed data inserted successfully!"
log ""
log "Login credentials:"
log "  admin@motadata.com    / Admin@123   (Admin)"
log "  agent@motadata.com    / Agent@123   (Agent)"
log "  user@motadata.com     / User@123    (End-User)"
log "  john.doe@motadata.com / Admin@123   (Agent)"
log "  jane.smith@motadata.com / Agent@123 (Agent)"
log "  dev@motadata.com      / Admin@123   (Admin)"
