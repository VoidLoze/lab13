# Лабораторная работа №13 — Вариант 3: Управление складом
ФИО: Буниатян Сюзанна Смбатовна
СЛОЖНОСТЬ: средняя
ГРУППА: 221131
Мультиагентная система (MAS) для автоматизации складских операций: приёмка, размещение, комплектация, инвентаризация.

## Состав системы

| Компонент | Путь | Технология |
|-----------|------|------------|
| NATS брокер | `docker-compose.yml` | Docker |
| Go-агенты | `agents/` | Go + nats.go |
| Оркестратор + API | `orchestrator/` | Python + FastAPI + nats-py |
| Документация | `docs/` | Markdown + Mermaid |

## Агенты (вариант 3)

1. **Приёмка** — `warehouse.receiving`
2. **Размещение** — `warehouse.placement`
3. **Комплектация** — `warehouse.picking`
4. **Инвентаризация** — `warehouse.inventory`

Подробнее: [docs/agents.md](docs/agents.md), архитектура: [docs/architecture.md](docs/architecture.md).

## Быстрый старт

### 0. Виртуальное окружение Python (рекомендуется)

```bash
cd /Users/nikitanovikov/Desktop/lab13
python3 -m venv .venv
source .venv/bin/activate   # Windows: .venv\Scripts\activate
pip install -r orchestrator/requirements.txt
```

Дальнейшие команды с Python выполняйте в активированном venv (`python`, `pip` из PATH).

### 1. NATS

```bash
docker-compose up -d
# если образ не скачивается (таймаут сети), альтернатива:
# brew install nats-server && nats-server -js -m 8222
```

### 2. Go-агенты (3 экземпляра для балансировки)

```bash
cd agents && go mod tidy
# Терминал 1 — три агента:
AGENT_ID=agent-1 LOG_FILE=../logs/agent-1.log go run ./cmd/agent &
AGENT_ID=agent-2 LOG_FILE=../logs/agent-2.log go run ./cmd/agent &
AGENT_ID=agent-3 LOG_FILE=../logs/agent-3.log go run ./cmd/agent &
```

Или: `chmod +x scripts/*.sh && ./scripts/start_agents.sh`

### 3. Оркестратор + REST API

```bash
cd orchestrator
# при активированном venv:
pip install -r requirements.txt
python -m uvicorn api:app --port 8000

# или через скрипт (использует python из активного venv или python3 из PATH):
../scripts/start_orchestrator.sh
```

### 4. Демо-запросы

```bash
./scripts/demo.sh
```

Пример вручную:

```bash
curl -X POST http://localhost:8000/tasks \
  -H "Content-Type: application/json" \
  -d '{"type":"warehouse.receiving","payload":{"sku":"SKU-1","quantity":100,"supplier":"Test","expected_qty":100}}'
```

## Тесты

```bash
# Go (агент)
cd agents && go test ./...

# Python (оркестратор)
cd orchestrator && pip install -r requirements.txt && pytest -v
```

## Выполненные задания (средняя сложность, вариант 3)

| № | Задание | Реализация |
|---|---------|------------|
| 1 | Роли агентов | `docs/agents.md` |
| 2 | Go-агент | `agents/cmd/agent/` |
| 3 | Оркестратор Python | `orchestrator/orchestrator/core.py` |
| 4 | NATS Docker | `docker-compose.yml` |
| 5 | Логирование + метрики | логи в `logs/`, `GET /metrics` |
| 6 | Retry + таймаут | `max_retries=3`, `asyncio.wait_for` |
| 7 | 3 экземпляра агента | queue group `warehouse-agents` |
| 8 | REST API | `orchestrator/api.py` (FastAPI) |
| 9 | Тесты | `agents/.../processor_test.go`, `orchestrator/tests/` |
| 10 | Диаграмма | `docs/architecture.md` (Mermaid) |
