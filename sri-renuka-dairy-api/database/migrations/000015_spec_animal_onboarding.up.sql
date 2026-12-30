ALTER TABLE animals
    ADD COLUMN height_cm NUMERIC(8,2),
    ADD COLUMN insurance_tag VARCHAR(120),
    ADD COLUMN pregnancy_status VARCHAR(20),
    ADD COLUMN pregnancy_months NUMERIC(5,2),
    ADD COLUMN expected_calving_date DATE,
    ADD COLUMN milking_status VARCHAR(30),
    ADD COLUMN calf_present VARCHAR(20),
    ADD COLUMN calf_sex VARCHAR(20),
    ADD COLUMN calf_health_note VARCHAR(500),
    ADD COLUMN initial_farm_milk_am_litres NUMERIC(14,3),
    ADD COLUMN initial_farm_milk_pm_litres NUMERIC(14,3),
    ADD COLUMN initial_farm_milk_date DATE;

ALTER TABLE animals ADD CONSTRAINT animals_pregnancy_status_chk CHECK (
    pregnancy_status IS NULL OR pregnancy_status IN ('PREGNANT', 'NOT_PREGNANT', 'UNKNOWN', 'NOT_APPLICABLE')
);
ALTER TABLE animals ADD CONSTRAINT animals_milking_status_chk CHECK (
    milking_status IS NULL OR milking_status IN ('IN_MILK', 'DRY', 'NOT_YET_MILKING', 'UNKNOWN')
);
ALTER TABLE animals ADD CONSTRAINT animals_calf_present_chk CHECK (
    calf_present IS NULL OR calf_present IN ('YES', 'NO', 'UNKNOWN')
);

ALTER TABLE animal_purchases
    ADD COLUMN seller_phone VARCHAR(40),
    ADD COLUMN seller_location VARCHAR(500),
    ADD COLUMN seller_morning_milk_litres NUMERIC(14,3),
    ADD COLUMN seller_evening_milk_litres NUMERIC(14,3),
    ADD COLUMN transport_details VARCHAR(500),
    ADD COLUMN arrival_recorded_at TIMESTAMPTZ;