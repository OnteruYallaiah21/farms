-- Repair environments where 000024 used conflicting permission UUIDs (health already uses 025/026).
INSERT INTO permissions (id, code, description) VALUES
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb030', 'sales.create', 'Record milk sales and manage buyers'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb031', 'sales.read', 'View milk sales and buyer list')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa1', id FROM permissions WHERE code IN ('sales.create', 'sales.read')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa2', id FROM permissions WHERE code IN ('sales.create', 'sales.read')
ON CONFLICT DO NOTHING;