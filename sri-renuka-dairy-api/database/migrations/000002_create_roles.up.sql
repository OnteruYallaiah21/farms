CREATE TABLE roles (
    id UUID PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    description TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT roles_name_unique UNIQUE (name),
    CONSTRAINT roles_name_chk CHECK (name IN ('ADMIN', 'OPERATOR', 'WORKER'))
);

CREATE TABLE permissions (
    id UUID PRIMARY KEY,
    code VARCHAR(100) NOT NULL,
    description TEXT NOT NULL,
    CONSTRAINT permissions_code_unique UNIQUE (code)
);

CREATE TABLE role_permissions (
    role_id UUID NOT NULL REFERENCES roles (id),
    permission_id UUID NOT NULL REFERENCES permissions (id),
    PRIMARY KEY (role_id, permission_id)
);

INSERT INTO roles (id, name, description) VALUES
    ('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa1', 'ADMIN', 'Farm administrator'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa2', 'OPERATOR', 'Farm operator'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa3', 'WORKER', 'Farm worker');

INSERT INTO permissions (id, code, description) VALUES
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb001', 'users.manage', 'Manage user accounts'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb002', 'users.read', 'Read user accounts'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb003', 'farms.manage', 'Manage farms'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb004', 'farms.read', 'Read farm details'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb005', 'audit.read', 'Read audit history'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb006', 'reports.read', 'Read operational reports'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb007', 'financial_reports.read', 'Read financial reports'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb008', 'animals.create', 'Register animals'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb009', 'animals.read', 'Read operational animal details'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb010', 'animals.update', 'Edit animal profiles'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb011', 'animals.purchase.read', 'View confidential purchase information'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb012', 'animals.purchase.write', 'Edit confidential purchase information'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb013', 'milk.create', 'Enter milk production'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb014', 'milk.read', 'Read milk records'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb015', 'milk.verify', 'Verify milk production'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb016', 'expenses.create', 'Create operating expenses'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb017', 'expenses.submit', 'Submit operating bills'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb018', 'expenses.approve', 'Approve operating bills'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb019', 'expenses.reject', 'Reject operating bills'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb020', 'expenses.return', 'Return operating bills');

INSERT INTO role_permissions (role_id, permission_id)
SELECT 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa1', id FROM permissions;

INSERT INTO role_permissions (role_id, permission_id)
SELECT 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa2', id
FROM permissions
WHERE code IN (
    'farms.read',
    'reports.read',
    'animals.read',
    'milk.create',
    'milk.read',
    'milk.verify',
    'expenses.create',
    'expenses.submit'
);

INSERT INTO role_permissions (role_id, permission_id)
SELECT 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa3', id
FROM permissions
WHERE code IN (
    'farms.read',
    'animals.read',
    'milk.create',
    'milk.read'
);
