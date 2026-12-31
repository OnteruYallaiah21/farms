.PHONY: dev dev-install setup migrate seed verify clean bootstrap bootstrap-serve api-setup api-run api-migrate api-seed api-test web-dev web-build web-lint docker-up docker-down docker-migrate docker-seed purge-demo-data seed-demo archive-snapshot archive-restore devtunnels devtunnel-login tunnels-stop

# Friend-friendly shortcuts (API lives in sri-renuka-dairy-api/)
setup: api-setup
migrate: api-migrate
seed: api-seed

# Start everything locally; open http://127.0.0.1:3000 (see docs/RUNBOOK.md).
dev:
	@chmod +x scripts/dev-local.sh
	./scripts/dev-local.sh

dev-install:
	@chmod +x scripts/dev-local.sh
	./scripts/dev-local.sh --install

# First-time: Docker + migrations + seed + npm install (see docs/RUNBOOK.md).
bootstrap:
	@chmod +x scripts/bootstrap-dev.sh
	./scripts/bootstrap-dev.sh

bootstrap-serve:
	@chmod +x scripts/bootstrap-dev.sh
	./scripts/bootstrap-dev.sh --serve

# Local build artifacts only (does not touch Docker volumes or the database).
clean:
	rm -rf sri-renuka-dairy-web/.next sri-renuka-dairy-web/out
	find . -name .DS_Store -delete 2>/dev/null || true
	$(MAKE) -C sri-renuka-dairy-api clean

verify:
	$(MAKE) -C sri-renuka-dairy-api test-integration
	$(MAKE) -C sri-renuka-dairy-web test

api-setup:
	$(MAKE) -C sri-renuka-dairy-api setup

api-run:
	$(MAKE) -C sri-renuka-dairy-api run

api-migrate:
	$(MAKE) -C sri-renuka-dairy-api migrate-up

api-seed:
	$(MAKE) -C sri-renuka-dairy-api seed

api-test:
	$(MAKE) -C sri-renuka-dairy-api test

web-dev:
	$(MAKE) -C sri-renuka-dairy-web dev

web-build:
	$(MAKE) -C sri-renuka-dairy-web build

web-lint:
	$(MAKE) -C sri-renuka-dairy-web lint

# Docker Compose lives in sri-renuka-dairy-api/ — safe to run from repo root or from sri-renuka-dairy-web/
docker-up:
	$(MAKE) -C sri-renuka-dairy-api docker-up-build

docker-down:
	$(MAKE) -C sri-renuka-dairy-api docker-down

docker-migrate:
	$(MAKE) -C sri-renuka-dairy-api docker-migrate

docker-seed:
	$(MAKE) -C sri-renuka-dairy-api docker-seed

purge-demo-data:
	DB_HOST=127.0.0.1 DB_PORT=5434 DB_PASSWORD=dfms-local $(MAKE) -C sri-renuka-dairy-api purge-demo-data

seed-demo:
	$(MAKE) -C sri-renuka-dairy-api seed-demo

archive-snapshot:
	$(MAKE) -C sri-renuka-dairy-api archive-snapshot

archive-restore:
	@test -n "$(ARCHIVE)" || (echo "Usage: CONFIRM_RESTORE=yes make archive-restore ARCHIVE=archives/sri-renuka-dairy_....tar.gz"; exit 1)
	$(MAKE) -C sri-renuka-dairy-api archive-restore ARCHIVE="$(ARCHIVE)" CONFIRM_RESTORE="$(CONFIRM_RESTORE)"

# Microsoft Dev Tunnels (brew install --cask devtunnel). Sign in once: make devtunnel-login
devtunnel-login:
	devtunnel user login -g

devtunnels:
	./scripts/start-devtunnels.sh

tunnels-stop:
	./scripts/stop-tunnels.sh

report-visuals-setup:
	cd scripts/report_visuals && python3 -m venv .venv && .venv/bin/pip install -r requirements.txt

.PHONY: report-visuals-setup report-visuals-smoke

report-visuals-smoke:
	@test -x scripts/report_visuals/.venv/bin/python3 || (echo "Run: make report-visuals-setup"; exit 1)
	echo '{"kind":"analytics","analytics":{"months":[{"month":"2025-01","milk_litres":"10","sales_inr":"1000","expenses_inr":"500"}],"daily_milk":[{"date":"2025-01-01","litres":"5"}],"expense_by_category":{"FEED":"200"},"bills_by_status":{"APPROVED":2}}}' | scripts/report_visuals/.venv/bin/python3 scripts/report_visuals/render_analytics.py | head -c 120
