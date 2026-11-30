package parseapi

import (
	"encoding/json"
	"os"
	"testing"
)

func TestPhoneFoundation(t *testing.T) {
	data, err := os.ReadFile("testdata/phone-foundation.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases struct {
		Carrier Carrier
		Caller  Caller
		HLR     HLR
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, value := range []*string{cases.Carrier.National, cases.Caller.National, cases.HLR.National} {
		if value == nil || *value != "(415) 375-5556" {
			t.Fatal("lost national format")
		}
	}
	for _, value := range []*string{cases.Carrier.Timezone, cases.Caller.Timezone, cases.HLR.Timezone} {
		if value == nil || *value != "America/Los_Angeles" {
			t.Fatal("lost timezone")
		}
	}
	if cases.Caller.Type == nil || *cases.Caller.Type != "unknown" || cases.Carrier.Type == nil || *cases.Carrier.Type != "mobile" {
		t.Fatal("lost type refinement")
	}
	if cases.HLR.Live == nil || *cases.HLR.Live || cases.HLR.Network != nil {
		t.Fatal("false/null changed")
	}
	var old Caller
	if err := json.Unmarshal([]byte(`{"phone":null,"valid":false,"country":null,"caller":null}`), &old); err != nil {
		t.Fatal(err)
	}
	if old.National != nil || old.Type != nil {
		t.Fatal("older payload fabricated facts")
	}
	encoded, err := json.Marshal(old)
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &wire); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"national", "international", "type", "state", "state_name", "timezone"} {
		if _, present := wire[field]; present {
			t.Fatalf("older response acquired field %s when re-encoded", field)
		}
	}
}
