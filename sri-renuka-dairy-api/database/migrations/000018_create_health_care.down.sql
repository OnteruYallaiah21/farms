DROP TABLE IF EXISTS treatments;
DROP TABLE IF EXISTS health_holds;

DELETE FROM role_permissions
WHERE permission_id IN (
    SELECT id FROM permissions WHERE code IN (
        'health.create', 'health.read', 'health.release', 'treatments.create', 'treatments.read'
    )
);
DELETE FROM permissions WHERE code IN (
    'health.create', 'health.read', 'health.release', 'treatments.create', 'treatments.read'
);