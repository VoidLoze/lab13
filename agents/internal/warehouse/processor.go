package warehouse

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type ReceivingPayload struct {
	SKU          string `json:"sku"`
	Quantity     int    `json:"quantity"`
	Supplier     string `json:"supplier"`
	DeliveryNote string `json:"delivery_note"`
	ExpectedQty  int    `json:"expected_qty"`
}

type PlacementPayload struct {
	ReceiptID string  `json:"receipt_id"`
	SKU       string  `json:"sku"`
	Quantity  int     `json:"quantity"`
	Category  string  `json:"category"`
	WeightKg  float64 `json:"weight_kg"`
}

type PickingPayload struct {
	OrderID  string `json:"order_id"`
	Priority string `json:"priority"`
	Items    []struct {
		SKU string `json:"sku"`
		Qty int    `json:"qty"`
	} `json:"items"`
}

type InventoryPayload struct {
	Zone    string `json:"zone"`
	SKUList []struct {
		SKU           string `json:"sku"`
		Expected      int    `json:"expected"`
		Counted       int    `json:"counted"`
	} `json:"sku_list"`
}

func ProcessTask(taskType, payload string) (string, error) {
	switch taskType {
	case "warehouse.receiving":
		return processReceiving(payload)
	case "warehouse.placement":
		return processPlacement(payload)
	case "warehouse.picking":
		return processPicking(payload)
	case "warehouse.inventory":
		return processInventory(payload)
	default:
		return "", fmt.Errorf("неизвестный тип задачи: %s", taskType)
	}
}

func processReceiving(payload string) (string, error) {
	var p ReceivingPayload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		return "", err
	}
	if p.SKU == "" || p.Quantity <= 0 {
		return "", fmt.Errorf("невалидные данные приёмки")
	}
	status := "accepted"
	notes := "Товар принят"
	if p.ExpectedQty > 0 {
		diff := abs(p.Quantity - p.ExpectedQty)
		threshold := int(float64(p.ExpectedQty) * 0.05)
		if diff > threshold {
			status = "rejected"
			notes = fmt.Sprintf("Расхождение с накладной: ожидалось %d, получено %d", p.ExpectedQty, p.Quantity)
		}
	}
	result := map[string]interface{}{
		"receipt_id":   fmt.Sprintf("RCV-%d", time.Now().UnixNano()%100000),
		"status":       status,
		"received_qty": p.Quantity,
		"sku":          p.SKU,
		"supplier":     p.Supplier,
		"notes":        notes,
	}
	out, _ := json.Marshal(result)
	return string(out), nil
}

func processPlacement(payload string) (string, error) {
	var p PlacementPayload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		return "", err
	}
	zone := "standard"
	if p.WeightKg > 20 {
		zone = "heavy"
	} else if strings.EqualFold(p.Category, "fragile") {
		zone = "fragile"
	}
	aisle := (hashSKU(p.SKU) % 10) + 1
	result := map[string]interface{}{
		"receipt_id":        p.ReceiptID,
		"location":          fmt.Sprintf("A%d-R%d-S%d", aisle, (aisle%5)+1, (aisle%3)+1),
		"zone":              zone,
		"placement_status":  "placed",
		"quantity":          p.Quantity,
	}
	out, _ := json.Marshal(result)
	return string(out), nil
}

func processPicking(payload string) (string, error) {
	var p PickingPayload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		return "", err
	}
	if p.OrderID == "" || len(p.Items) == 0 {
		return "", fmt.Errorf("пустой заказ")
	}
	pickList := make([]map[string]interface{}, 0, len(p.Items))
	totalQty := 0
	for i, item := range p.Items {
		pickList = append(pickList, map[string]interface{}{
			"sku":   item.SKU,
			"qty":   item.Qty,
			"aisle": fmt.Sprintf("A%d", (i%10)+1),
		})
		totalQty += item.Qty
	}
	estMinutes := totalQty / 10
	if estMinutes < 1 {
		estMinutes = 1
	}
	status := "complete"
	if p.Priority == "high" {
		estMinutes = max(1, estMinutes-2)
	}
	result := map[string]interface{}{
		"order_id":           p.OrderID,
		"pick_list":          pickList,
		"picked_qty":         totalQty,
		"status":             status,
		"estimated_minutes":  estMinutes,
	}
	out, _ := json.Marshal(result)
	return string(out), nil
}

func processInventory(payload string) (string, error) {
	var p InventoryPayload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		return "", err
	}
	discrepancies := []map[string]interface{}{}
	critical := 0
	for _, item := range p.SKUList {
		if item.Expected == 0 {
			continue
		}
		diff := abs(item.Counted - item.Expected)
		pct := float64(diff) / float64(item.Expected) * 100
		if pct > 2 {
			level := "warning"
			if pct > 10 {
				level = "critical"
				critical++
			}
			discrepancies = append(discrepancies, map[string]interface{}{
				"sku":      item.SKU,
				"expected": item.Expected,
				"counted":  item.Counted,
				"diff_pct": pct,
				"level":    level,
			})
		}
	}
	accuracy := 100.0
	if len(p.SKUList) > 0 {
		accuracy = float64(len(p.SKUList)-len(discrepancies)) / float64(len(p.SKUList)) * 100
	}
	result := map[string]interface{}{
		"zone":              p.Zone,
		"report_id":         fmt.Sprintf("INV-%d", time.Now().UnixNano()%100000),
		"discrepancies":     discrepancies,
		"critical_count":    critical,
		"accuracy_percent":  accuracy,
	}
	out, _ := json.Marshal(result)
	return string(out), nil
}

func hashSKU(sku string) int {
	h := 0
	for _, c := range sku {
		h = h*31 + int(c)
	}
	if h < 0 {
		h = -h
	}
	return h
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
