#!/usr/bin/env bash
# Обновление проекта на сервере: git pull → тесты → сборка → перезапуск сервиса.
# Запуск на VPS из /opt/edumatch:  ./deploy/deploy.sh
set -euo pipefail
cd "$(dirname "$0")/.."

git pull --ff-only
(cd backend && go test ./... && go build -o bin/edumatch ./cmd/server)
(cd frontend && npm ci && npm run build)
sudo systemctl restart edumatch
sleep 2
curl -fsS http://127.0.0.1:8080/health && echo " — сервис работает"
