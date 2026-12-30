DROP TABLE IF EXISTS milk_sales;
DROP TABLE IF EXISTS milk_customers;

DELETE FROM role_permissions
WHERE permission_id IN (
    SELECT id FROM permissions WHERE code IN ('sales.create', 'sales.read')
);
DELETE FROM permissions WHERE code IN ('sales.create', 'sales.read');