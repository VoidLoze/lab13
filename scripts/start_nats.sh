#!/bin/bash
set -e
cd "$(dirname "$0")/.."

if command -v docker-compose >/dev/null 2>&1; then
  docker-compose up -d
elif docker compose version >/dev/null 2>&1; then
  docker compose up -d
else
  echo "Docker Compose не найден. Установите или запустите NATS локально:"
  echo "  brew install nats-server && nats-server -js -m 8222"
  exit 1
fi

echo "NATS: nats://localhost:4222 (мониторинг: http://localhost:8222)"
