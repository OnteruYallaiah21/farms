ALTER TABLE milk_entries
    ADD COLUMN started_by UUID REFERENCES users (id),
    ADD COLUMN milking_started_at TIMESTAMPTZ,
    ADD COLUMN collected_at TIMESTAMPTZ;

UPDATE milk_entries
SET started_by = submitted_by,
    milking_started_at = submitted_at,
    collected_at = submitted_at
WHERE milking_started_at IS NULL;

ALTER TABLE milk_entries
    ALTER COLUMN started_by SET NOT NULL,
    ALTER COLUMN milking_started_at SET NOT NULL,
    ALTER COLUMN submitted_by DROP NOT NULL,
    ALTER COLUMN submitted_at DROP NOT NULL,
    ALTER COLUMN quantity_litres DROP NOT NULL,
    ALTER COLUMN fat_percent DROP NOT NULL,
    ALTER COLUMN feed_name DROP NOT NULL,
    ALTER COLUMN feed_qty_kg DROP NOT NULL;

ALTER TABLE milk_entries DROP CONSTRAINT milk_entries_status_chk;
ALTER TABLE milk_entries ADD CONSTRAINT milk_entries_status_chk CHECK (status IN ('STARTED', 'SUBMITTED'));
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
