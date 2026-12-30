ALTER TABLE animal_purchases
    DROP COLUMN IF EXISTS arrival_recorded_at,
    DROP COLUMN IF EXISTS transport_details,
    DROP COLUMN IF EXISTS seller_evening_milk_litres,
    DROP COLUMN IF EXISTS seller_morning_milk_litres,
    DROP COLUMN IF EXISTS seller_location,
    DROP COLUMN IF EXISTS seller_phone;

ALTER TABLE animals DROP CONSTRAINT IF EXISTS animals_calf_present_chk;
ALTER TABLE animals DROP CONSTRAINT IF EXISTS animals_milking_status_chk;
ALTER TABLE animals DROP CONSTRAINT IF EXISTS animals_pregnancy_status_chk;

ALTER TABLE animals
    DROP COLUMN IF EXISTS initial_farm_milk_date,
    DROP COLUMN IF EXISTS initial_farm_milk_pm_litres,
    DROP COLUMN IF EXISTS initial_farm_milk_am_litres,
    DROP COLUMN IF EXISTS calf_health_note,
    DROP COLUMN IF EXISTS calf_sex,
    DROP COLUMN IF EXISTS calf_present,
    DROP COLUMN IF EXISTS milking_status,
    DROP COLUMN IF EXISTS expected_calving_date,
    DROP COLUMN IF EXISTS pregnancy_months,
    DROP COLUMN IF EXISTS pregnancy_status,
    DROP COLUMN IF EXISTS insurance_tag,
    DROP COLUMN IF EXISTS height_cm;