import asyncio
import json
import os
import uuid
from typing import Any, Dict, Optional

import nats

from .logger import setup_logger

logger = setup_logger()


class AgentOrchestrator:
    """Оркестратор мультиагентной системы склада (вариант 3)."""

    def __init__(
        self,
        nats_url: Optional[str] = None,
        max_retries: int = 3,
        retry_delay: float = 1.0,
    ):
        self.nats_url = nats_url or os.getenv("NATS_URL", "nats://localhost:4222")
        self.max_retries = max_retries
        self.retry_delay = retry_delay
        self.nc: Optional[nats.NATS] = None
        self.results: Dict[str, asyncio.Future] = {}
        self.processed_count = 0
        self.error_count = 0

    async def connect(self) -> None:
        self.nc = await nats.connect(self.nats_url)
        await self.nc.subscribe("tasks.completed", cb=self.on_result)
        logger.info("Оркестратор подключён к NATS: %s", self.nats_url)

    async def on_result(self, msg) -> None:
        try:
            result = json.loads(msg.data.decode())
            task_id = result.get("task_id")
            if task_id and task_id in self.results:
                self.results[task_id].set_result(msg.data.decode())
                del self.results[task_id]
                self.processed_count += 1
                logger.info("Получен результат задачи %s", task_id)
        except Exception as e:
            logger.error("Ошибка обработки результата: %s", e)
            self.error_count += 1

    async def send_task(
        self,
        task_type: str,
        payload: dict,
        timeout: int = 30,
    ) -> dict:
        last_error: Optional[Exception] = None

        for attempt in range(1, self.max_retries + 1):
            try:
                return await self._send_task_once(task_type, payload, timeout)
            except TimeoutError as e:
                last_error = e
                logger.error(
                    "Таймаут задачи (попытка %d/%d): %s",
                    attempt,
                    self.max_retries,
                    e,
                )
                if attempt < self.max_retries:
                    await asyncio.sleep(self.retry_delay)
            except Exception as e:
                last_error = e
                logger.error(
                    "Ошибка отправки (попытка %d/%d): %s",
                    attempt,
                    self.max_retries,
                    e,
                )
                if attempt < self.max_retries:
                    await asyncio.sleep(self.retry_delay)

        self.error_count += 1
        raise last_error or TimeoutError("Задача не выполнена")

    async def _send_task_once(
        self,
        task_type: str,
        payload: dict,
        timeout: int,
    ) -> dict:
        if not self.nc:
            raise RuntimeError("Оркестратор не подключён к NATS")

        task_id = str(uuid.uuid4())
        task = {
            "id": task_id,
            "type": task_type,
            "payload": json.dumps(payload, ensure_ascii=False),
        }

        future: asyncio.Future = asyncio.get_running_loop().create_future()
        self.results[task_id] = future

        logger.info("Отправка задачи %s типа %s", task_id, task_type)
        await self.nc.publish("tasks.process", json.dumps(task).encode())

        try:
            raw = await asyncio.wait_for(future, timeout=timeout)
            return json.loads(raw)
        except asyncio.TimeoutError:
            self.results.pop(task_id, None)
            raise TimeoutError(f"Задача {task_id} не выполнена за {timeout} сек")

    async def close(self) -> None:
        if self.nc:
            await self.nc.close()

    def metrics(self) -> Dict[str, Any]:
        return {
            "processed_tasks": self.processed_count,
            "errors": self.error_count,
        }
