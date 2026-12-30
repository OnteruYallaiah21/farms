.PHONY: setup migrate seed verify api-setup api-run api-migrate api-seed api-test web-dev web-build web-lint docker-up docker-down docker-migrate docker-seed devtunnels devtunnel-login tunnels-stop

# Friend-friendly shortcuts (API lives in sri-renuka-dairy-api/)
setup: api-setup
migrate: api-migrate
seed: api-seed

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
