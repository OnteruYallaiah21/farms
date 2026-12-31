-- Remove demo / operational rows for a farm. Keeps farm, users, roles, and sheds.
-- Dev-only: briefly disables animals_no_delete so you can start from an empty herd.
\set ON_ERROR_STOP on

BEGIN;

DELETE FROM milk_sales
WHERE farm_id = :'farm_id'::uuid;

DELETE FROM milk_customers
WHERE farm_id = :'farm_id'::uuid;

DELETE FROM bill_attachments
WHERE farm_id = :'farm_id'::uuid;

DELETE FROM bill_decisions
WHERE farm_id = :'farm_id'::uuid;

DELETE FROM operating_bills
WHERE farm_id = :'farm_id'::uuid;

DELETE FROM treatments
WHERE farm_id = :'farm_id'::uuid;

DELETE FROM health_holds
WHERE farm_id = :'farm_id'::uuid;

DELETE FROM feed_entries
WHERE farm_id = :'farm_id'::uuid;

DELETE FROM milk_entries
WHERE farm_id = :'farm_id'::uuid;

DELETE FROM daily_activities
WHERE farm_id = :'farm_id'::uuid;

DELETE FROM herd_reports
WHERE farm_id = :'farm_id'::uuid;

DELETE FROM animal_change_requests
WHERE farm_id = :'farm_id'::uuid;

DELETE FROM financial_entries
WHERE farm_id = :'farm_id'::uuid;

DELETE FROM animal_purchase_attachments
WHERE purchase_id IN (SELECT id FROM animal_purchases WHERE farm_id = :'farm_id'::uuid);

DELETE FROM animal_purchase_payments
WHERE purchase_id IN (SELECT id FROM animal_purchases WHERE farm_id = :'farm_id'::uuid);

DELETE FROM animal_purchase_costs
WHERE purchase_id IN (SELECT id FROM animal_purchases WHERE farm_id = :'farm_id'::uuid);

DELETE FROM animal_purchases
WHERE farm_id = :'farm_id'::uuid;

ALTER TABLE animals DISABLE TRIGGER animals_no_delete;

DELETE FROM animals
WHERE farm_id = :'farm_id'::uuid;

ALTER TABLE animals ENABLE TRIGGER animals_no_delete;

DELETE FROM animal_number_sequences
WHERE farm_id = :'farm_id'::uuid;

DELETE FROM audit_logs
WHERE farm_id = :'farm_id'::uuid;

DELETE FROM request_keys
WHERE farm_id = :'farm_id'::uuid;

COMMIT;