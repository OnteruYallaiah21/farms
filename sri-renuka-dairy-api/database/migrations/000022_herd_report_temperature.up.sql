ALTER TABLE herd_reports
    ADD COLUMN temperature_c NUMERIC(5, 2);

ALTER TABLE herd_reports
    ADD CONSTRAINT herd_reports_temperature_chk
    CHECK (
        temperature_c IS NULL
        OR (temperature_c >= 30 AND temperature_c <= 45)
    );