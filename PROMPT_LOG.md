# PROMPT_LOG — Лабораторная работа №13

**Студент:** Буниатян Сюзанна Смбатовна  
**Группа:** 221131  
**Вариант:** 3 — Управление складом  
**Инструмент:** Cursor AI (Claude)

---

## Промпт 1

**Дата:** 2026-05-20  
**Запрос:**
> в проекте есть файл Лабораторная работа №13.pdf надо сделать задание полностью, у меня 3 вариант

**Цель:** Реализовать все 10 заданий средней сложности для варианта «Управление складом».

**Результат:**
- Прочитан PDF с заданием, определены 4 типа агентов (приёмка, размещение, комплектация, инвентаризация).
- Создана структура проекта: Go-агенты, Python-оркестратор, FastAPI, docker-compose (NATS), документация, тесты.
- Пройдены unit-тесты Go (6) и Python (5).

---

## Промпт 2

**Дата:** 2026-05-20  
**Запрос (обратная связь преподавателя):**
> В core.py используется asyncio.get_event_loop().create_future() — заменить на get_running_loop() или asyncio.Future().  
> Убрать мёртвый код simulate_result() в test_send_task_success.  
> start_orchestrator.sh не должен хардкодить .venv.  
> Добавить PROMPT_LOG.md.

**Цель:** Исправить замечания по code review и добавить обязательный файл PROMPT_LOG.

**Результат:**
- `core.py`: `asyncio.get_running_loop().create_future()`.
- `test_orchestrator.py`: удалён неиспользуемый код, обновлён тест `test_on_result_sets_future`.
- `start_orchestrator.sh`: использует `$VIRTUAL_ENV/bin/python` или `python3` из PATH.
- `README.md`: добавлена секция создания venv.
- Создан данный файл `PROMPT_LOG.md`.

---

## Итоговая структура решения

| Задание | Файл |
|---------|------|
| 1. Роли агентов | `docs/agents.md` |
| 2. Go-агент | `agents/cmd/agent/main.go` |
| 3. Оркестратор | `orchestrator/orchestrator/core.py` |
| 4. NATS Docker | `docker-compose.yml` |
| 5. Логирование | `logs/`, `orchestrator/orchestrator/logger.py` |
| 6. Retry + таймаут | `AgentOrchestrator.send_task()` |
| 7. 3 экземпляра агента | queue group `warehouse-agents` |
| 8. REST API | `orchestrator/api.py` |
| 9. Тесты | `agents/internal/warehouse/processor_test.go`, `orchestrator/tests/` |
| 10. Диаграмма | `docs/architecture.md` |
