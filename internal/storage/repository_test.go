package storage

import (
	"encoding/json"
	"testing"
)

func TestMarshalAttributes(t *testing.T) {
	raw, err := marshalAttributes(map[string]string{
		"PortState": "4",
		"FECActv":   "N/A",
	})
	if err != nil {
		t.Fatalf("marshalAttributes returned error: %v", err)
	}

	var decoded map[string]string
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal marshaled attributes: %v", err)
	}
	if decoded["PortState"] != "4" {
		t.Fatalf("expected PortState=4, got %q", decoded["PortState"])
	}
}

func TestMarshalAttributesNil(t *testing.T) {
	raw, err := marshalAttributes(nil)
	if err != nil {
		t.Fatalf("marshalAttributes returned error: %v", err)
	}
	if string(raw) != "{}" {
		t.Fatalf("expected empty JSON object, got %s", raw)
	}
}

func TestFindSharpNodeID(t *testing.T) {
	nodeIDs := map[string]int64{
		"0xswitch1": 100,
	}

	id, ok := findSharpNodeID("switch1", nodeIDs)
	if !ok {
		t.Fatal("expected sharp guid to match node guid with 0x prefix")
	}
	if id != 100 {
		t.Fatalf("expected id 100, got %d", id)
	}
}

func TestFindSharpNodeIDMissing(t *testing.T) {
	_, ok := findSharpNodeID("switch2", map[string]int64{"0xswitch1": 100})
	if ok {
		t.Fatal("did not expect match for missing switch")
	}
}
