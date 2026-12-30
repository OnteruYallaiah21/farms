DROP TRIGGER IF EXISTS animals_lock_number ON animals;
DROP TRIGGER IF EXISTS animals_no_delete ON animals;
DROP FUNCTION IF EXISTS animals_lock_animal_no();
DROP FUNCTION IF EXISTS animals_prevent_delete();
DROP TABLE IF EXISTS animal_number_sequences;
