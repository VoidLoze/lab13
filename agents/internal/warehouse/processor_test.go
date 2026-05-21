package warehouse

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestProcessReceiving_Accepted(t *testing.T) {
	payload, _ := json.Marshal(ReceivingPayload{
		SKU: "SKU-001", Quantity: 100, Supplier: "ООО Поставщик",
		DeliveryNote: "DN-1", ExpectedQty: 100,
	})
	out, err := ProcessTask("warehouse.receiving", string(payload))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, `"status":"accepted"`) && !strings.Contains(out, `"status": "accepted"`) {
		t.Errorf("expected accepted status, got %s", out)
	}
}

func TestProcessReceiving_Rejected(t *testing.T) {
	payload, _ := json.Marshal(ReceivingPayload{
		SKU: "SKU-002", Quantity: 50, ExpectedQty: 100,
	})
	out, err := ProcessTask("warehouse.receiving", string(payload))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, "rejected") {
		t.Errorf("expected rejected status, got %s", out)
	}
}

func TestProcessPlacement_HeavyZone(t *testing.T) {
	payload, _ := json.Marshal(PlacementPayload{
		ReceiptID: "RCV-1", SKU: "HEAVY-1", Quantity: 5, WeightKg: 25,
	})
	out, err := ProcessTask("warehouse.placement", string(payload))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, `"zone":"heavy"`) && !strings.Contains(out, `"zone": "heavy"`) {
		t.Errorf("expected heavy zone, got %s", out)
	}
}

func TestProcessPicking_Complete(t *testing.T) {
	payload := `{"order_id":"ORD-1","priority":"normal","items":[{"sku":"A","qty":2}]}`
	out, err := ProcessTask("warehouse.picking", payload)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, "complete") {
		t.Errorf("expected complete status, got %s", out)
	}
}

func TestProcessInventory_Discrepancy(t *testing.T) {
	payload := `{"zone":"A1","sku_list":[{"sku":"X","expected":100,"counted":80}]}`
	out, err := ProcessTask("warehouse.inventory", payload)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, "discrepancies") {
		t.Errorf("expected discrepancies in output, got %s", out)
	}
}

func TestProcessTask_UnknownType(t *testing.T) {
	_, err := ProcessTask("unknown.type", `{}`)
	if err == nil {
		t.Fatal("expected error for unknown task type")
	}
}
