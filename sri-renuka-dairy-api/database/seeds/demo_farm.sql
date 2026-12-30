-- Demo / test dataset for local UI and QA (idempotent). Requires base seed (farm, users, sheds).
\set ON_ERROR_STOP on

-- Fixed demo entity IDs
-- Animals: 44444444-4444-4444-4444-4444444444{01,02,03,04,601}
-- Bills:   66666666-6666-6666-6666-6666666666{01,02}

DELETE FROM bill_decisions WHERE bill_id IN (
  '66666666-6666-6666-6666-666666666601',
  '66666666-6666-6666-6666-666666666602'
);
DELETE FROM operating_bills WHERE id IN (
  '66666666-6666-6666-6666-666666666601',
  '66666666-6666-6666-6666-666666666602'
);
DELETE FROM animal_change_requests WHERE id = 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaa01';
DELETE FROM daily_activities WHERE id = '99999999-9999-9999-9999-999999999901';
DELETE FROM feed_entries WHERE id = '88888888-8888-8888-8888-888888888802';
DELETE FROM milk_entries WHERE id = '88888888-8888-8888-8888-888888888801';
DELETE FROM herd_reports WHERE id = 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb901';
DELETE FROM animal_purchase_payments WHERE purchase_id = '55555555-5555-5555-5555-555555555501';
DELETE FROM animal_purchase_costs WHERE purchase_id = '55555555-5555-5555-5555-555555555501';
DELETE FROM animal_purchases WHERE id = '55555555-5555-5555-5555-555555555501';
DELETE FROM financial_entries WHERE id = '77777777-7777-7777-7777-777777777701';
-- Animal rows are permanent (no DELETE). Upsert by animal_no.

UPDATE animals
SET shed_id = '33333333-3333-3333-3333-333333333332'
WHERE farm_id = '11111111-1111-1111-1111-111111111111'
  AND shed_id = '33333333-3333-3333-3333-333333333333';

DELETE FROM sheds
WHERE id = '33333333-3333-3333-3333-333333333333'
  AND farm_id = '11111111-1111-1111-1111-111111111111';
INSERT INTO animals (
  id, farm_id, animal_no, ear_tag, name, species, sex, breed, life_stage, origin,
  age_years, arrival_date, shed_id, colour, milk_eligibility, status,
  created_by, created_at, version
) VALUES
  (
    '44444444-4444-4444-4444-444444444401',
    '11111111-1111-1111-1111-111111111111',
    'BF-001', 'TAG-LAK-01', 'Lakshmi', 'BUFFALO', 'FEMALE', 'Murrah', 'ADULT', 'PURCHASED',
    4, '2025-06-15', '33333333-3333-3333-3333-333333333332', 'Black', 'ELIGIBLE', 'ACTIVE',
    '22222222-2222-2222-2222-222222222221', NOW() - INTERVAL '180 days', 1
  ),
  (
    '44444444-4444-4444-4444-444444444402',
    '11111111-1111-1111-1111-111111111111',
    'BF-002', 'TAG-GAN-02', 'Ganga', 'BUFFALO', 'FEMALE', 'Murrah', 'ADULT', 'BORN_HERE',
    3, '2025-09-01', '33333333-3333-3333-3333-333333333332', 'Grey', 'ELIGIBLE', 'ACTIVE',
    '22222222-2222-2222-2222-222222222221', NOW() - INTERVAL '90 days', 1
  ),
  (
    '44444444-4444-4444-4444-444444444403',
    '11111111-1111-1111-1111-111111111111',
    'CT-001', 'TAG-RAM-01', 'Rama', 'CATTLE', 'MALE', 'Ongole', 'ADULT', 'PURCHASED',
    2, '2025-11-10', '33333333-3333-3333-3333-333333333332', 'Brown', 'HELD', 'ACTIVE',
    '22222222-2222-2222-2222-222222222221', NOW() - INTERVAL '45 days', 1
  ),
  (
    '44444444-4444-4444-4444-444444444404',
    '11111111-1111-1111-1111-111111111111',
    'BF-003', 'TAG-CALF-01', 'Chintu', 'BUFFALO', 'MALE', 'Murrah', 'CALF', 'BORN_HERE',
    0, '2026-11-01', '33333333-3333-3333-3333-333333333332', 'Black', 'PENDING', 'ACTIVE',
    '22222222-2222-2222-2222-222222222221', NOW() - INTERVAL '30 days', 1
  ),
  (
    '44444444-4444-4444-4444-444444446601',
    '11111111-1111-1111-1111-111111111111',
    'BUF-601', 'TAG-NAR-601', 'Narmada', 'BUFFALO', 'FEMALE', 'Murrah', 'ADULT', 'BORN_HERE',
    6, '2020-03-20', '33333333-3333-3333-3333-333333333331', 'Black', 'ELIGIBLE', 'DEAD',
    '22222222-2222-2222-2222-222222222221', NOW() - INTERVAL '2000 days', 2
  )
ON CONFLICT (farm_id, animal_no) DO UPDATE SET
  ear_tag = EXCLUDED.ear_tag,
  name = EXCLUDED.name,
  species = EXCLUDED.species,
  sex = EXCLUDED.sex,
  breed = EXCLUDED.breed,
  life_stage = EXCLUDED.life_stage,
  origin = EXCLUDED.origin,
  age_years = EXCLUDED.age_years,
  arrival_date = EXCLUDED.arrival_date,
  shed_id = EXCLUDED.shed_id,
  colour = EXCLUDED.colour,
  milk_eligibility = EXCLUDED.milk_eligibility,
  status = EXCLUDED.status,
  updated_at = NOW(),
  version = animals.version + 1;

INSERT INTO animal_number_sequences (farm_id, species, next_value, updated_at)
VALUES
  ('11111111-1111-1111-1111-111111111111', 'BUFFALO', 4, NOW()),
  ('11111111-1111-1111-1111-111111111111', 'CATTLE', 2, NOW())
ON CONFLICT (farm_id, species) DO UPDATE
SET next_value = GREATEST(animal_number_sequences.next_value, EXCLUDED.next_value),
    updated_at = NOW();

INSERT INTO animal_purchases (
  id, farm_id, animal_id, seller_name, seller_village, purchase_date, price_inr, invoice_no, created_by, created_at, version
) VALUES (
  '55555555-5555-5555-5555-555555555501',
  '11111111-1111-1111-1111-111111111111',
  (SELECT id FROM animals WHERE farm_id = '11111111-1111-1111-1111-111111111111' AND animal_no = 'BF-001'),
  'Ramesh Naidu', 'Tenali', '2025-06-10', 85000.00, 'INV-LAK-2025',
  '22222222-2222-2222-2222-222222222221', NOW() - INTERVAL '180 days', 1
)
ON CONFLICT (animal_id) DO UPDATE SET
  seller_name = EXCLUDED.seller_name,
  price_inr = EXCLUDED.price_inr,
  invoice_no = EXCLUDED.invoice_no;

INSERT INTO animal_purchase_costs (id, purchase_id, cost_type, payee, amount_inr)
VALUES (
  '55555555-5555-5555-5555-555555555511',
  '55555555-5555-5555-5555-555555555501',
  'TRANSPORT', 'Local transport', 1500.00
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO animal_purchase_payments (
  id, farm_id, purchase_id, payee, amount_inr, method, reference, paid_at, created_by, created_at
) VALUES (
  '55555555-5555-5555-5555-555555555521',
  '11111111-1111-1111-1111-111111111111',
  '55555555-5555-5555-5555-555555555501',
  'Ramesh Naidu', 40000.00, 'CASH', 'RCPT-LAK-1',
  TIMESTAMPTZ '2025-06-10 10:00:00+05:30',
  '22222222-2222-2222-2222-222222222221', NOW() - INTERVAL '180 days'
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO operating_bills (
  id, farm_id, vendor_name, bill_date, invoice_no, category, description, total_inr, paid_inr,
  method, receipt_ref, status, submitted_by, submitted_at, created_by, created_at, version
) VALUES
  (
    '66666666-6666-6666-6666-666666666601',
    '11111111-1111-1111-1111-111111111111',
    'Green Fodder Mart', (CURRENT_DATE - 2), 'GF-2026-88', 'FEED', 'Green fodder bales for main shed',
    4800.00, 0, 'UPI', 'RCPT-GF-88', 'SUBMITTED',
    '22222222-2222-2222-2222-222222222222', NOW() - INTERVAL '1 day',
    '22222222-2222-2222-2222-222222222222', NOW() - INTERVAL '1 day', 1
  ),
  (
    '66666666-6666-6666-6666-666666666602',
    '11111111-1111-1111-1111-111111111111',
    'Vet Supplies', (CURRENT_DATE - 10), 'VS-44', 'MEDICAL', 'Deworming medicine stock',
    2200.00, 2200.00, 'CASH', 'RCPT-VS-44', 'APPROVED',
    '22222222-2222-2222-2222-222222222222', NOW() - INTERVAL '9 days',
    '22222222-2222-2222-2222-222222222222', NOW() - INTERVAL '9 days', 2
  )
ON CONFLICT (id) DO UPDATE SET status = EXCLUDED.status, version = EXCLUDED.version;

INSERT INTO bill_decisions (id, farm_id, bill_id, admin_id, outcome, comment, created_at)
VALUES (
  '66666666-6666-6666-6666-666666666611',
  '11111111-1111-1111-1111-111111111111',
  '66666666-6666-6666-6666-666666666602',
  '22222222-2222-2222-2222-222222222221',
  'APPROVED', 'Receipt matches medicine delivery.', NOW() - INTERVAL '8 days'
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO financial_entries (
  id, farm_id, entry_date, category, description, amount_inr, method, reference, payee, created_by, created_at, version
) VALUES (
  '77777777-7777-7777-7777-777777777701',
  '11111111-1111-1111-1111-111111111111',
  (CURRENT_DATE - 5), 'FEED', 'Concentrate bulk purchase (admin recorded)', 12500.00, 'BANK', 'NEFT-FEED-01',
  'Sri Feeds Co-op', '22222222-2222-2222-2222-222222222221', NOW() - INTERVAL '5 days', 1
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO milk_entries (
  id, farm_id, animal_id, farm_date, session, quantity_litres, fat_percent, temperature_c,
  status, started_by, milking_started_at, submitted_by, submitted_at, collected_at, created_at, version
) VALUES (
  '88888888-8888-8888-8888-888888888801',
  '11111111-1111-1111-1111-111111111111',
  (SELECT id FROM animals WHERE farm_id = '11111111-1111-1111-1111-111111111111' AND animal_no = 'BF-001'),
  (NOW() AT TIME ZONE 'Asia/Kolkata')::date,
  'MORNING', 6.750, 7.10, 38.60,
  'SUBMITTED',
  '22222222-2222-2222-2222-222222222222',
  date_trunc('day', NOW() AT TIME ZONE 'Asia/Kolkata') + TIME '06:15',
  '22222222-2222-2222-2222-222222222222',
  date_trunc('day', NOW() AT TIME ZONE 'Asia/Kolkata') + TIME '08:20',
  date_trunc('day', NOW() AT TIME ZONE 'Asia/Kolkata') + TIME '08:20',
  NOW(), 1
)
ON CONFLICT (farm_id, animal_id, farm_date, session) DO UPDATE SET
  quantity_litres = EXCLUDED.quantity_litres,
  fat_percent = EXCLUDED.fat_percent,
  status = EXCLUDED.status,
  submitted_by = EXCLUDED.submitted_by,
  submitted_at = EXCLUDED.submitted_at,
  collected_at = EXCLUDED.collected_at;

INSERT INTO feed_entries (
  id, farm_id, animal_id, farm_date, session, feed_type, feed_name, quantity_kg, status,
  submitted_by, fed_at, submitted_at, created_at, version
) VALUES (
  '88888888-8888-8888-8888-888888888802',
  '11111111-1111-1111-1111-111111111111',
  (SELECT id FROM animals WHERE farm_id = '11111111-1111-1111-1111-111111111111' AND animal_no = 'BF-002'),
  (NOW() AT TIME ZONE 'Asia/Kolkata')::date,
  'MORNING', 'GREEN_FODDER', 'Green fodder', 4.500, 'SUBMITTED',
  '22222222-2222-2222-2222-222222222222',
  date_trunc('day', NOW() AT TIME ZONE 'Asia/Kolkata') + TIME '07:00',
  date_trunc('day', NOW() AT TIME ZONE 'Asia/Kolkata') + TIME '07:00',
  NOW(), 1
)
ON CONFLICT (farm_id, animal_id, farm_date, session, feed_type) DO UPDATE SET
  quantity_kg = EXCLUDED.quantity_kg,
  submitted_at = EXCLUDED.submitted_at;

INSERT INTO daily_activities (
  id, farm_id, animal_id, farm_date, session,
  milk_quantity_litres, fat_percent, temperature_c, feed_intake, water_intake, behaviour,
  abnormal_observed, remarks, status, recorded_by, recorded_at, created_at, version
) VALUES (
  '99999999-9999-9999-9999-999999999901',
  '11111111-1111-1111-1111-111111111111',
  (SELECT id FROM animals WHERE farm_id = '11111111-1111-1111-1111-111111111111' AND animal_no = 'BF-001'),
  (NOW() AT TIME ZONE 'Asia/Kolkata')::date,
  'MORNING',
  6.750, 7.10, 38.40, 'NORMAL', 'NORMAL', 'NORMAL',
  false, 'Demo daily activity row (spec unified form).', 'SUBMITTED',
  '22222222-2222-2222-2222-222222222222', NOW(), NOW(), 1
)
ON CONFLICT (farm_id, animal_id, farm_date, session) DO UPDATE SET
  milk_quantity_litres = EXCLUDED.milk_quantity_litres,
  fat_percent = EXCLUDED.fat_percent,
  remarks = EXCLUDED.remarks;

INSERT INTO animal_change_requests (
  id, farm_id, animal_id, requested_by, kind, reason, current_snapshot, proposed_value,
  animal_version, status, created_at, version
) VALUES (
  'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaa01',
  '11111111-1111-1111-1111-111111111111',
  (SELECT id FROM animals WHERE farm_id = '11111111-1111-1111-1111-111111111111' AND animal_no = 'BF-002'),
  '22222222-2222-2222-2222-222222222222',
  'CORRECTION',
  'Name should match ear-tag register spelling.',
  '{"animal_no":"BF-002","name":"Ganga","breed":"Murrah","milk_eligibility":"ELIGIBLE"}'::jsonb,
  '{"animal_no":"BF-002","name":"Ganga Devi","breed":"Murrah","milk_eligibility":"ELIGIBLE","shed_id":"33333333-3333-3333-3333-333333333332"}'::jsonb,
  1, 'PENDING', NOW() - INTERVAL '2 hours', 1
)
ON CONFLICT (id) DO UPDATE SET reason = EXCLUDED.reason, proposed_value = EXCLUDED.proposed_value;

INSERT INTO herd_reports (
  id, farm_id, animal_id, kind, notes, farm_date, image_key, image_content_type, image_size_bytes,
  reported_by, reported_at, created_at, version
) VALUES (
  'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbb901',
  '11111111-1111-1111-1111-111111111111',
  (SELECT id FROM animals WHERE farm_id = '11111111-1111-1111-1111-111111111111' AND animal_no = 'CT-001'),
  'INCIDENT',
  'Minor leg scrape observed during evening check. Demo photo placeholder.',
  (NOW() AT TIME ZONE 'Asia/Kolkata')::date - 1,
  'demo/herd-report-rama-incident.jpg',
  'image/jpeg',
  2048,
  '22222222-2222-2222-2222-222222222222',
  NOW() - INTERVAL '1 day',
  NOW() - INTERVAL '1 day',
  1
)
ON CONFLICT (id) DO NOTHING;