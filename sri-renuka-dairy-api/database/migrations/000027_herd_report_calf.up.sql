ALTER TABLE herd_reports
    ADD COLUMN calf_id UUID REFERENCES animals (id);

CREATE INDEX herd_reports_calf_idx ON herd_reports (calf_id);
