ALTER TABLE milk_entries DROP CONSTRAINT IF EXISTS milk_entries_submit_fields_chk;
ALTER TABLE milk_entries
    ADD CONSTRAINT milk_entries_submit_fields_chk
    CHECK (
        status = 'STARTED'
        OR (
            submitted_by IS NOT NULL
            AND submitted_at IS NOT NULL
            AND collected_at IS NOT NULL
            AND quantity_litres IS NOT NULL
            AND fat_percent IS NOT NULL
        )
    );

ALTER TABLE milk_entries DROP CONSTRAINT IF EXISTS milk_entries_temperature_chk;
ALTER TABLE milk_entries DROP COLUMN IF EXISTS temperature_c;