# Архитектура MAS — Вариант 3: Управление складом

## Компоненты

| Компонент | Технология | Назначение |
|-----------|------------|------------|
| NATS Broker | Docker | Обмен сообщениями между агентами и оркестратором |
| Go-агенты | Go + nats.go | Обработка задач склада (1–3 экземпляра на тип) |
| Оркестратор | Python + asyncio + nats-py | Маршрутизация задач, retry, таймауты |
| REST API | FastAPI | HTTP-интерфейс для запуска задач |
| Логи | Файл + консоль | INFO/ERROR, метрики обработанных задач |

## Диаграмма взаимодействия

```mermaid
sequenceDiagram
    participant Client as REST Client
    participant API as FastAPI
    participant Orch as Оркестратор Python
    participant NATS as NATS Broker
    participant A1 as Go-агент (queue group)
    participant A2 as Go-агент (queue group)

    Client->>API: POST /tasks
    API->>Orch: send_task(type, payload)
    Orch->>NATS: publish tasks.process
    NATS->>A1: deliver (балансировка)
    A1->>NATS: publish tasks.completed
    NATS->>Orch: on_result
    Orch->>API: result
    API->>Client: JSON response
```

## Каналы NATS

- `tasks.process` — входящие задачи (подписка агентов с queue group `warehouse-agents`)
- `tasks.completed` — результаты выполнения

## Обработка ошибок

- Таймаут ожидания результата: 30 с (настраивается)
- Retry при сбое: до 3 попыток с паузой 1 с
- Логирование ERROR при таймауте и исчерпании retry

## Масштабирование (задание 7)

Несколько экземпляров одного Go-агента подписаны на `tasks.process` с одной queue group — NATS распределяет задачи между ними (round-robin).
