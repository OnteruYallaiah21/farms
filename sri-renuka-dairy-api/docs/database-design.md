# Database design

The API owns the `dairy_management` database.

Schema changes are applied with golang-migrate from `database/migrations`. Seed data is applied separately.

Farm-owned records include `farm_id`. Queries that load a farm-owned row include both `id` and `farm_id`. Foreign keys are farm-scoped so one farm cannot attach another farm’s animal.

Money uses `NUMERIC(16,2)`. Quantities use `NUMERIC(14,3)`. Units are explicit. Binary float is not used for money.

## Live Phase 1 tables

- `farms`
- `roles`
- `permissions`
- `role_permissions`
- `users`
- `user_roles`
- `user_farm_memberships`
- `refresh_tokens`
- `audit_logs`
- `sheds`
- `animals`
- `animal_purchases`
- `animal_purchase_costs`
- `animal_purchase_payments`
- `financial_entries`
- `operating_bills`
- `bill_decisions`
- `request_keys`
- `animal_change_requests`
- `milk_entries`
- `feed_entries`

## Designed tables

### Access and settings

| Table | One row per | Key columns |
|---|---|---|
| `settings_versions` | published settings | `farm_id`, `version`, `effective_at`, `payload` |

`users`, `roles`, and `user_farm_memberships` remain the live membership model. Role values stay `ADMIN`, `OPERATOR`, and `WORKER`.

### Animals

| Table | One row per | Key columns | Access |
|---|---|---|---|
| `animals` | animal | `id`, `farm_id`, `animal_no`, `ear_tag`, `species`, `breed`, `sex`, `dob`, `age_months`, `age_as_of`, `dam_id`, `origin`, `shed_id`, `version` | Admin writes. Safe read for the team. No price columns |
| `animal_purchases` | acquisition | `id`, `animal_id`, `seller_id`, `purchase_date`, `price_inr`, `invoice_no`, `version` | Admin only. Unique `animal_id` |
| `animal_purchase_costs` | charge | `purchase_id`, `type`, `payee`, `amount_inr` | Admin only |
| `animal_purchase_files` | document | `purchase_id`, `private_key`, `media_type`, `uploaded_by` | Admin only. No public URLs |
| `animal_purchase_payments` | transfer | `purchase_id`, `payee`, `amount_inr`, `method`, `reference`, `paid_at` | Admin only |
| `animal_change_requests` | correction | `animal_id`, `kind`, `proposed_value`, `reason`, `status` | Operator reports. Admin decides |
| `animal_revisions` | edit | `animal_id`, `version`, `changed_by`, `reason`, `before_data`, `after_data` | Admin only |

### Daily work

| Table | One row per | Key columns |
|---|---|---|
| `shifts` | shift | `farm_id`, `farm_date`, `shift`, `shed_id`, `created_by`, `status` |
| `tasks` | assignment | `shift_id`, `form_type`, `assignee_id`, `animal_id`, `group_id`, `status`, `version` |
| `daily_entries` | activity | `farm_id`, `task_id`, `form_type`, `author_id`, `state`, `current_revision` |
| `daily_entry_versions` | revision | `entry_id`, `revision`, `fields_snapshot`, `submitted_at` |
| `reviews` | review | `entry_id`, `revision`, `reviewer_id`, `status` |
| `review_decisions` | decision | `review_id`, `outcome`, `comment`, `decided_at` |
| `review_comments` | comment | `review_id`, `author_id`, `body`, `visibility` |

Submitted snapshots are not rewritten. Editing requires the latest version.

### Care, milk, and stock

| Area | Tables | Rules |
|---|---|---|
| Care | `observations`, `treatments`, `health_holds`, `breeding_events` | Animal or group scope, unit, method, `observed_at`, release evidence |
| Milk | `milk_entries`, `milk_batches`, `batch_inputs`, `quality_tests`, `milk_movements` | Farm date, milking start, and collection time are stamped automatically. Submitted records stay locked. Verified quantity posts once. Held and available balances stay separate |
| Feed and water | `feed_events`, `water_events` | Link stock issue. Do not invent per-animal water amounts |
| Stock | `stock_items`, `stock_lots`, `stock_movements` | Lock available quantity before posting |

### Operating bills

| Table | One row per | Key columns |
|---|---|---|
| `operating_bills` | bill | `farm_id`, `supplier_id`, `invoice_no`, `bill_date`, `submitted_by`, `status`, `current_revision` |
| `bill_versions` | revision | `bill_id`, `revision`, `purpose`, `total_inr`, `paid_inr` |
| `bill_lines` | item | `bill_id`, `revision`, `item_id`, `category`, `quantity`, `unit`, `rate`, `tax`, `discount` |
| `bill_attachments` | file | `bill_id`, `revision`, `storage_key`, `media_type`, `uploaded_by` |
| `bill_decisions` | decision | `bill_id`, `revision`, `admin_id`, `outcome`, `comment` |
| `operating_payments` | payment | `bill_id`, `payer`, `payee`, `amount`, `method`, `reference` |

Animal acquisition never uses these tables. Unique decision per bill revision. Comment must be nonblank. Attachments require at least one receipt on submit.

### Trading, partners, and close

| Area | Tables | Rules |
|---|---|---|
| Trading | `buyers`, `rate_versions`, `sales`, `sale_lines`, `receipts`, `receipt_allocations` | Prevent over-allocation |
| Partners | `partners`, `partner_movements`, `share_versions` | Admin only |
| Controls | `correction_requests`, `day_closes`, `attachments` | One current close per farm and day. Snapshots are append-only |

Correction requests exclude private acquisition fields.

## Minimum rules

- Store `occurred_at` and `recorded_at` as `TIMESTAMPTZ`. Also store farm date.
- Unique farm, actor, and request key in `request_keys`. Repeating the same key and payload returns the stored response. The same key with a different payload returns `409`. Guard duplicate scheduled milk sessions. Extra milkings use a separate sequence.
- Index farm, date, and status for queues. Index animal and event time for history. Index buyer and due date for balances.
- Store private evidence references, restrict access, and back up attachments with the database.
- Exclude credentials from logs.
