# Основные команды проекта. Go должен быть в PATH, Node.js 20+.
.PHONY: test test-verbose build run seed seed-reset frontend-dev frontend-build lint

test:            ## модульные тесты бэкенда (одной командой)
	cd backend && go test ./...

test-verbose:
	cd backend && go test -v ./...

build:           ## сборка бинарника API и фронтенда
	cd backend && go build -o bin/edumatch ./cmd/server
	cd frontend && npm ci && npm run build

run:             ## запустить API (миграции применятся автоматически)
	cd backend && go run ./cmd/server

seed:            ## заполнить базу демо-данными
	cd backend && go run ./cmd/seed

seed-reset:      ## очистить базу и заполнить заново
	cd backend && go run ./cmd/seed -reset

frontend-dev:
	cd frontend && npm run dev

lint:
	cd backend && go vet ./...
	cd frontend && npm run lint
