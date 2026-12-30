DROP TABLE IF EXISTS feed_entries;

ALTER TABLE milk_entries DROP CONSTRAINT IF EXISTS milk_entries_submit_fields_chk;
ALTER TABLE milk_entries ADD CONSTRAINT milk_entries_submit_fields_chk CHECK (
    status = 'STARTED'
    OR (
        submitted_by IS NOT NULL
        AND submitted_at IS NOT NULL
        AND collected_at IS NOT NULL
        AND quantity_litres IS NOT NULL
        AND fat_percent IS NOT NULL
        AND feed_name IS NOT NULL
        AND feed_qty_kg IS NOT NULL
    )
);

DELETE FROM role_permissions
WHERE permission_id IN (
    SELECT id FROM permissions WHERE code IN ('feed.create', 'feed.read')
);
DELETE FROM permissions WHERE code IN ('feed.create', 'feed.read');
