GO ?= go
PANDA_API_DIR := apps/api
PANDA_WEB_DIR := apps/web
PANDA_MIGRATIONS_DIR := apps/api/ent/migrate/migrations

.PHONY: panda-api-test panda-api-run panda-api-tidy panda-api-generate panda-proto panda-seed

panda-api-test:
	cd $(PANDA_API_DIR) && $(GO) test ./...

panda-api-run:
	cd $(PANDA_API_DIR) && $(GO) run ./cmd/api

panda-api-tidy:
	cd $(PANDA_API_DIR) && $(GO) mod tidy

panda-api-generate: panda-proto
	cd $(PANDA_API_DIR) && $(GO) generate ./ent

panda-proto:
	cd $(PANDA_API_DIR) && $(GO) tool github.com/bufbuild/buf/cmd/buf generate ../.. --config ../../buf.yaml --template ../../buf.gen.yaml

panda-seed:
	cd $(PANDA_API_DIR) && $(GO) run ./cmd/seed

.PHONY: panda-compose-config panda-compose-up panda-db-migrate panda-smoke

panda-compose-config:
	docker compose -f docker-compose.panda.yml config

panda-compose-up:
	docker compose -f docker-compose.panda.yml up --build

panda-db-migrate:
	@set -e; \
	for migration in $(PANDA_MIGRATIONS_DIR)/*.sql; do \
		echo "Applying $$migration"; \
		docker compose -f docker-compose.panda.yml exec -T postgres psql -v ON_ERROR_STOP=1 -U postgres -d panda_meet < "$$migration"; \
	done

panda-smoke:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/panda-smoke.ps1

.PHONY: panda-web-install panda-web-dev panda-web-build panda-mvp-verify

panda-web-install:
	cd $(PANDA_WEB_DIR) && npm install

panda-web-dev:
	cd $(PANDA_WEB_DIR) && npm run dev

panda-web-build:
	cd $(PANDA_WEB_DIR) && npm run build

panda-mvp-verify:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/verify-mvp.ps1
