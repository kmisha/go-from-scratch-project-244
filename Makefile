.PHONY: build test lint
build:
	go build -o bin/gendiff ./cmd/gendiff
test:
	go test ./...
lint:
	$(LINTER) run ./...

LINTER := $(if $(wildcard bin/golangci-lint),bin/golangci-lint,golangci-lint)
COVERAGE_MIN ?= 80

.PHONY: test-coverage
test-coverage:
	go test -coverpkg=.,./formatters,./internal/... -coverprofile=coverage.out .
	go tool cover -func=coverage.out > coverage.txt
	awk '/^total:/ {print; ok = ($$3+0 >= $(COVERAGE_MIN))} END {exit !ok}' coverage.txt
