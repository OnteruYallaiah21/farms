CREATE TABLE animal_number_sequences (
    farm_id UUID NOT NULL REFERENCES farms (id),
    species VARCHAR(20) NOT NULL,
    next_value INTEGER NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (farm_id, species),
    CONSTRAINT animal_number_sequences_species_chk CHECK (species IN ('BUFFALO', 'CATTLE')),
    CONSTRAINT animal_number_sequences_next_chk CHECK (next_value >= 1)
);

INSERT INTO animal_number_sequences (farm_id, species, next_value)
SELECT
    farm_id,
    species,
    MAX(substring(animal_no FROM 4)::int)
FROM animals
WHERE (species = 'BUFFALO' AND animal_no ~ '^BF-[0-9]+$')
   OR (species = 'CATTLE' AND animal_no ~ '^CT-[0-9]+$')
GROUP BY farm_id, species;

CREATE OR REPLACE FUNCTION animals_prevent_delete()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    RAISE EXCEPTION 'animal records are permanent';
END;
$$;

CREATE TRIGGER animals_no_delete
    BEFORE DELETE ON animals
    FOR EACH ROW
    EXECUTE FUNCTION animals_prevent_delete();

CREATE OR REPLACE FUNCTION animals_lock_animal_no()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    IF NEW.animal_no IS DISTINCT FROM OLD.animal_no THEN
        RAISE EXCEPTION 'animal number cannot be changed';
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER animals_lock_number
    BEFORE UPDATE OF animal_no ON animals
    FOR EACH ROW
    EXECUTE FUNCTION animals_lock_animal_no();
