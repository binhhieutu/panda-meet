GO ?= go
PANDA_API_DIR := apps/api

.PHONY: panda-api-test panda-api-run panda-api-tidy

panda-api-test:
	cd $(PANDA_API_DIR) && $(GO) test ./...

panda-api-run:
	cd $(PANDA_API_DIR) && $(GO) run ./cmd/api

panda-api-tidy:
	cd $(PANDA_API_DIR) && $(GO) mod tidy
