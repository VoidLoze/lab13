#!/bin/bash
# Задание 7: запуск 3 экземпляров одного Go-агента (балансировка через queue group)
set -e
cd "$(dirname "$0")/../agents"

export NATS_URL="${NATS_URL:-nats://localhost:4222}"
export QUEUE_GROUP="${QUEUE_GROUP:-warehouse-agents}"

for i in 1 2 3; do
  export AGENT_ID="warehouse-agent-$i"
  export LOG_FILE="../logs/agent-$i.log"
  go run ./cmd/agent &
  echo "Запущен агент $AGENT_ID (PID $!)"
done

echo "3 агента слушают tasks.process (queue group: $QUEUE_GROUP)"
wait
