DROP INDEX IF EXISTS herd_reports_calf_idx;

ALTER TABLE herd_reports
    DROP COLUMN IF EXISTS calf_id;
