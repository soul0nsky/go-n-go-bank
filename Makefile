# Makefile go-n-go-bank. Go ставится нативно arm64; на машине с Rosetta-шеллом
# используйте `arch -arm64 go ...`, переменная GO это учитывает.
GO ?= go
TOOLS_BIN := $(shell $(GO) env GOPATH)/bin

.PHONY: help up down migrate keys run build test race fmt vet tidy tools

help:
	@echo "Цели: up down migrate keys run build test race fmt vet tidy tools"

tools:         ## установить форматтеры gofumpt + goimports
	$(GO) install mvdan.cc/gofumpt@latest
	$(GO) install golang.org/x/tools/cmd/goimports@latest

up:            ## поднять PostgreSQL 17 в Docker (миграции применяются автоматически)
	docker compose up -d

down:          ## остановить контейнер БД
	docker compose down

migrate:       ## применить миграции вручную (если БД уже существует)
	docker exec -i go-n-go-bank-db psql -U bank -d bank < migrations/0001_init.sql

keys:          ## сгенерировать PGP-пару в ./secrets
	$(GO) run ./scripts/genkeys

run:           ## запустить сервер
	$(GO) run ./cmd/bankd

build:         ## собрать бинарь
	$(GO) build -o bankd ./cmd/bankd

test:          ## запустить тесты
	$(GO) test ./...

race:          ## запустить тесты под детектором гонок
	$(GO) test -race ./...

fmt:           ## форматирование: gofumpt (строже gofmt) + goimports (группировка импортов)
	@if [ -x "$(TOOLS_BIN)/gofumpt" ]; then $(TOOLS_BIN)/gofumpt -w . ; else echo "gofumpt не найден, ставлю make tools; пока gofmt"; gofmt -w . ; fi
	@if [ -x "$(TOOLS_BIN)/goimports" ]; then $(TOOLS_BIN)/goimports -local go-n-go-bank -w . ; fi

vet:           ## статический анализ
	$(GO) vet ./...

tidy:          ## привести go.mod/go.sum в порядок
	$(GO) mod tidy
