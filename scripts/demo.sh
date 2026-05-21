#!/bin/bash
# Демонстрация всех типов задач склада через REST API
set -e
API="${API_URL:-http://localhost:8000}"

echo "=== 1. Приёмка товара ==="
curl -s -X POST "$API/tasks" -H "Content-Type: application/json" -d '{
  "type": "warehouse.receiving",
  "payload": {"sku": "SKU-100", "quantity": 50, "supplier": "ООО Склад+", "delivery_note": "DN-42", "expected_qty": 50}
}' | python3 -m json.tool

echo ""
echo "=== 2. Размещение на полках ==="
curl -s -X POST "$API/tasks" -H "Content-Type: application/json" -d '{
  "type": "warehouse.placement",
  "payload": {"receipt_id": "RCV-001", "sku": "SKU-100", "quantity": 50, "category": "standard", "weight_kg": 5}
}' | python3 -m json.tool

echo ""
echo "=== 3. Комплектация заказа ==="
curl -s -X POST "$API/tasks" -H "Content-Type: application/json" -d '{
  "type": "warehouse.picking",
  "payload": {"order_id": "ORD-777", "priority": "high", "items": [{"sku": "SKU-100", "qty": 10}, {"sku": "SKU-200", "qty": 5}]}
}' | python3 -m json.tool

echo ""
echo "=== 4. Инвентаризация ==="
curl -s -X POST "$API/tasks" -H "Content-Type: application/json" -d '{
  "type": "warehouse.inventory",
  "payload": {"zone": "A1", "sku_list": [{"sku": "SKU-100", "expected": 100, "counted": 98}, {"sku": "SKU-200", "expected": 50, "counted": 50}]}
}' | python3 -m json.tool

echo ""
echo "=== Метрики ==="
curl -s "$API/metrics" | python3 -m json.tool
