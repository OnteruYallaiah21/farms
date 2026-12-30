DROP TABLE IF EXISTS herd_reports;

DELETE FROM role_permissions
WHERE permission_id IN (
    SELECT id FROM permissions WHERE code IN ('herd_reports.create', 'herd_reports.read')
);
DELETE FROM permissions WHERE code IN ('herd_reports.create', 'herd_reports.read');

UPDATE animals SET status = 'EXITED' WHERE status IN ('REPORTED', 'DEAD');
ALTER TABLE animals DROP CONSTRAINT IF EXISTS animals_status_chk;
ALTER TABLE animals ADD CONSTRAINT animals_status_chk CHECK (status IN ('DRAFT', 'ACTIVE', 'EXITED'));
