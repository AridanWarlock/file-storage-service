.DEFAULT_GOAL := check

BIN := $(CURDIR)/.bin
LOGS := $(CURDIR)/.logs
MODULE := filestorage
GCI_VERSION := v0.14.0
GOLANGCI_LINT_VERSION := v2.15.0
MOCKERY_VERSION := v3.9.2
GOOSE_VERSION := v3.30.2
SQLC_VERSION := v1.31.1
GOOSE_TAGS := no_clickhouse no_mssql no_mysql no_sqlite3 no_vertica no_ydb
GCI_SECTIONS := -s standard -s default -s 'prefix($(MODULE))'

.PHONY: up tools fmt fmt-check lint test test-race check mocks sqlc migrate

up:
	sh scripts/up.sh

tools:
	@mkdir -p "$(BIN)"
	cd backend && GOBIN="$(BIN)" go install github.com/daixiang0/gci@$(GCI_VERSION)
	cd backend && GOBIN="$(BIN)" go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	cd backend && GOBIN="$(BIN)" go install github.com/vektra/mockery/v3@$(MOCKERY_VERSION)
	cd backend && GOBIN="$(BIN)" go install -tags='$(GOOSE_TAGS)' github.com/pressly/goose/v3/cmd/goose@$(GOOSE_VERSION)
	cd backend && GOBIN="$(BIN)" go install github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION)

sqlc:
	cd backend && "$(BIN)/sqlc" generate

fmt:
	@cd backend && gofmt -w cmd internal pkg && "$(BIN)/gci" write $(GCI_SECTIONS) cmd internal pkg

fmt-check:
	@cd backend && files="$$(gofmt -l cmd internal pkg)" && { test -z "$$files" || { printf '%s\n' "$$files"; exit 1; }; }
	@cd backend && files="$$("$(BIN)/gci" list $(GCI_SECTIONS) cmd internal pkg)" && { test -z "$$files" || { printf '%s\n' "$$files"; exit 1; }; }

lint:
	@mkdir -p "$(LOGS)"
	@cd backend && { "$(BIN)/golangci-lint" run >"$(LOGS)/lint.log" 2>&1 && tail -n 1 "$(LOGS)/lint.log" || { status=$$?; cat "$(LOGS)/lint.log"; exit "$$status"; }; }

test:
	@mkdir -p "$(LOGS)"
	@cd backend && { go test ./... >"$(LOGS)/test.log" 2>&1 && printf 'Tests passed\n' || { status=$$?; cat "$(LOGS)/test.log"; exit "$$status"; }; }

test-race:
	@mkdir -p "$(LOGS)"
	@cd backend && { go test -race ./... >"$(LOGS)/test-race.log" 2>&1 && printf 'Race tests passed\n' || { status=$$?; cat "$(LOGS)/test-race.log"; exit "$$status"; }; }

check: fmt-check lint test

mocks:
	cd backend && "$(BIN)/mockery"
	$(MAKE) fmt

migrate:
	GOOSE_DRIVER=postgres "$(BIN)/goose" -dir backend/migrations up
