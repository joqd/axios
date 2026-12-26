GO ?= go

ifeq ($(OS),Windows_NT)
BINARY := bin/bot.exe
else
BINARY := bin/bot
endif

ifneq (,$(wildcard .env))
include .env
export APP_ENV BOT_TOKEN DB_PATH TELEGRAM_PROXY_URL
endif

.PHONY: gen lint test check run build

gen:
ifneq (,$(wildcard sqlc.yaml sqlc.yml))
	sqlc generate
else
	@echo "sqlc config not found; skipping code generation"
endif

lint:
	golangci-lint run ./...

test:
	$(GO) test ./...

check: gen
	@git diff --exit-code -- internal/*/db
	$(MAKE) lint
	$(MAKE) test

run:
	$(GO) run ./cmd/bot

build:
	$(GO) build -trimpath -ldflags="-s -w" -o $(BINARY) ./cmd/bot
