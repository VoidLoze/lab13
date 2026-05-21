import asyncio
import json
from unittest.mock import AsyncMock, MagicMock, patch

import pytest

from orchestrator.core import AgentOrchestrator


@pytest.fixture
def orchestrator():
    return AgentOrchestrator(nats_url="nats://localhost:4222", max_retries=2, retry_delay=0.01)


@pytest.mark.asyncio
async def test_on_result_sets_future(orchestrator):
    task_id = "test-task-123"
    loop = asyncio.get_event_loop()
    future = loop.create_future()
    orchestrator.results[task_id] = future

    result_data = {"task_id": task_id, "success": True, "output": "{}"}
    msg = MagicMock()
    msg.data = json.dumps(result_data).encode()

    await orchestrator.on_result(msg)

    assert future.done()
    assert orchestrator.processed_count == 1


@pytest.mark.asyncio
async def test_send_task_success(orchestrator):
    mock_nc = AsyncMock()
    orchestrator.nc = mock_nc

    async def simulate_result():
        await asyncio.sleep(0.05)
        for tid, fut in list(orchestrator.results.items()):
            if not fut.done():
                fut.set_result(
                    json.dumps({"task_id": tid, "success": True, "output": '{"ok":true}'})
                )

    with patch.object(orchestrator, "_send_task_once", new_callable=AsyncMock) as mock_send:
        mock_send.return_value = {"task_id": "x", "success": True, "output": "{}"}
        result = await orchestrator.send_task("warehouse.receiving", {"sku": "A", "quantity": 10})
        assert result["success"] is True


@pytest.mark.asyncio
async def test_send_task_retry_on_timeout(orchestrator):
    call_count = 0

    async def failing_once(*args, **kwargs):
        nonlocal call_count
        call_count += 1
        if call_count < 2:
            raise TimeoutError("timeout")
        return {"task_id": "ok", "success": True, "output": "{}"}

    with patch.object(orchestrator, "_send_task_once", side_effect=failing_once):
        result = await orchestrator.send_task("warehouse.picking", {"order_id": "1", "items": []})
        assert result["success"] is True
        assert call_count == 2


@pytest.mark.asyncio
async def test_send_task_exhausted_retries(orchestrator):
    orchestrator.max_retries = 2

    async def always_fail(*args, **kwargs):
        raise TimeoutError("always")

    with patch.object(orchestrator, "_send_task_once", side_effect=always_fail):
        with pytest.raises(TimeoutError):
            await orchestrator.send_task("warehouse.inventory", {"zone": "A1"})


def test_metrics(orchestrator):
    orchestrator.processed_count = 5
    orchestrator.error_count = 1
    m = orchestrator.metrics()
    assert m["processed_tasks"] == 5
    assert m["errors"] == 1
