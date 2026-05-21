#!/usr/bin/env python3
"""Локальная демонстрация без REST API (оркестратор напрямую)."""
import asyncio
import json

from orchestrator.core import AgentOrchestrator


async def main():
    orch = AgentOrchestrator()
    await orch.connect()

    tasks = [
        (
            "warehouse.receiving",
            {"sku": "SKU-100", "quantity": 50, "supplier": "Test", "expected_qty": 50},
        ),
        (
            "warehouse.placement",
            {"receipt_id": "RCV-1", "sku": "SKU-100", "quantity": 50, "weight_kg": 5},
        ),
        (
            "warehouse.picking",
            {
                "order_id": "ORD-1",
                "priority": "high",
                "items": [{"sku": "SKU-100", "qty": 3}],
            },
        ),
        (
            "warehouse.inventory",
            {
                "zone": "A1",
                "sku_list": [{"sku": "SKU-100", "expected": 100, "counted": 95}],
            },
        ),
    ]

    for task_type, payload in tasks:
        print(f"\n--- {task_type} ---")
        result = await orch.send_task(task_type, payload)
        print(json.dumps(result, ensure_ascii=False, indent=2))

    print("\nМетрики:", orch.metrics())
    await orch.close()


if __name__ == "__main__":
    asyncio.run(main())
