DELETE FROM milk_entries WHERE status = 'STARTED';

ALTER TABLE milk_entries DROP CONSTRAINT IF EXISTS milk_entries_submit_fields_chk;
ALTER TABLE milk_entries DROP CONSTRAINT milk_entries_status_chk;
ALTER TABLE milk_entries ADD CONSTRAINT milk_entries_status_chk CHECK (status IN ('SUBMITTED'));

ALTER TABLE milk_entries
    ALTER COLUMN submitted_by SET NOT NULL,
    ALTER COLUMN submitted_at SET NOT NULL,
    ALTER COLUMN quantity_litres SET NOT NULL,
    ALTER COLUMN fat_percent SET NOT NULL,
    ALTER COLUMN feed_name SET NOT NULL,
    ALTER COLUMN feed_qty_kg SET NOT NULL;

ALTER TABLE milk_entries
    DROP COLUMN IF EXISTS collected_at,
    DROP COLUMN IF EXISTS milking_started_at,
    DROP COLUMN IF EXISTS started_by;
