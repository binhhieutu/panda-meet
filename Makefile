
PANDA_API_DIR := apps/api

.PHONY: panda-api-test panda-api-run panda-api-tidy

panda-api-test:
	cd $(PANDA_API_DIR) && go test ./...

panda-api-run:
	cd $(PANDA_API_DIR) && go run ./cmd/api

panda-api-tidy:
	cd $(PANDA_API_DIR) && go mod tidy
