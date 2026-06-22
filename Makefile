GO ?= go
PANDA_API_DIR := apps/api

.PHONY: panda-api-test panda-api-run panda-api-tidy panda-api-generate panda-seed

panda-api-test:
	cd $(PANDA_API_DIR) && $(GO) test ./...

panda-api-run:
	cd $(PANDA_API_DIR) && $(GO) run ./cmd/api

panda-api-tidy:
	cd $(PANDA_API_DIR) && $(GO) mod tidy

panda-api-generate:
	cd $(PANDA_API_DIR) && $(GO) generate ./ent

panda-seed:
	cd $(PANDA_API_DIR) && $(GO) run ./cmd/seed

.PHONY: panda-compose-config panda-smoke

panda-compose-config:
	docker compose -f docker-compose.panda.yml config

panda-smoke:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/panda-smoke.ps1
