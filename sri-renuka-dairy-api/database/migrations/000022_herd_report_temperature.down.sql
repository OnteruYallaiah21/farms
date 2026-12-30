ALTER TABLE herd_reports DROP CONSTRAINT IF EXISTS herd_reports_temperature_chk;
ALTER TABLE herd_reports DROP COLUMN IF EXISTS temperature_c;