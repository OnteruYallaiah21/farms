ALTER TABLE milk_entries
    ADD COLUMN temperature_c NUMERIC(5, 2);

UPDATE milk_entries
SET temperature_c = 38.00
WHERE status = 'SUBMITTED' AND temperature_c IS NULL;

ALTER TABLE milk_entries
    ADD CONSTRAINT milk_entries_temperature_chk
    CHECK (
        temperature_c IS NULL
        OR (temperature_c >= 30 AND temperature_c <= 45)
    );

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
            AND temperature_c IS NOT NULL
        )
    );