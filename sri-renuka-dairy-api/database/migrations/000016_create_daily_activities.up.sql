CREATE TABLE daily_activities (
    id UUID PRIMARY KEY,
    farm_id UUID NOT NULL REFERENCES farms (id),
    animal_id UUID NOT NULL REFERENCES animals (id),
    farm_date DATE NOT NULL,
    session VARCHAR(20) NOT NULL,
    milk_quantity_litres NUMERIC(14,3),
    fat_percent NUMERIC(5,2),
    temperature_c NUMERIC(5,2),
    weight_kg NUMERIC(14,3),
    feed_intake VARCHAR(30) NOT NULL DEFAULT 'NOT_OBSERVED',
    water_intake VARCHAR(30) NOT NULL DEFAULT 'NOT_OBSERVED',
    behaviour VARCHAR(30) NOT NULL DEFAULT 'NORMAL',
    abnormal_observed BOOLEAN NOT NULL DEFAULT false,
    abnormal_notes VARCHAR(500),
    remarks VARCHAR(500),
    status VARCHAR(20) NOT NULL DEFAULT 'SUBMITTED',
    recorded_by UUID NOT NULL REFERENCES users (id),
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    version INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT daily_activities_session_chk CHECK (session IN ('MORNING', 'EVENING')),
    CONSTRAINT daily_activities_feed_intake_chk CHECK (
        feed_intake IN ('NORMAL', 'LESS_THAN_USUAL', 'NOT_EATING', 'NOT_OBSERVED')
    ),
    CONSTRAINT daily_activities_water_intake_chk CHECK (
        water_intake IN ('NORMAL', 'LESS_THAN_USUAL', 'EXCESSIVE', 'NOT_OBSERVED')
    ),
    CONSTRAINT daily_activities_behaviour_chk CHECK (
        behaviour IN ('NORMAL', 'UNUSUAL', 'WEAK', 'RESTLESS', 'OTHER')
    ),
    CONSTRAINT daily_activities_status_chk CHECK (status IN ('SUBMITTED')),
    CONSTRAINT daily_activities_unique_period UNIQUE (farm_id, animal_id, farm_date, session),
    CONSTRAINT daily_activities_abnormal_notes_chk CHECK (
        abnormal_observed = false OR (abnormal_notes IS NOT NULL AND char_length(trim(abnormal_notes)) >= 3)
    )
);

CREATE INDEX daily_activities_farm_date_idx ON daily_activities (farm_id, farm_date DESC, animal_id);
CREATE INDEX daily_activities_animal_date_idx ON daily_activities (animal_id, farm_date DESC);