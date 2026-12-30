# Seeds

Schema migrations create roles and permissions.

Local sample farm and users are applied by `make seed`. Seed data is never mixed into schema migrations.

Local development accounts: **Admin** (`support@rdairyfarms.com` / `Welcome@8`, username `admin`) and **Supervisor** (`operator@sri-renuka.local`, API role `OPERATOR`). A legacy `worker` account may exist for API tests only; the product UI treats it as Supervisor.

After base inserts, `demo_farm.sql` loads sample animals, milk, feed, daily activity, bills, corrections, and finance rows. Re-run `make seed` to refresh demo data.

Web QA reference: `/settings/test-data` (Admin). See `docs/test-data-and-views.md`.

These accounts must stay disabled in production.
