package kir

import (
	"strings"
	"testing"
)

func TestDataModelContract(t *testing.T) {
	for _, model := range []string{"ilp32", "lp64", "llp64"} {
		m := testRecordModule()
		bits, _ := DataModelPointerBits(model)
		m.DataModel, m.PointerBits = model, uint16(bits)
		data, _, err := Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		m, err = Decode(data)
		if err != nil || m.DataModel != model {
			t.Fatalf("roundtrip: %v", err)
		}
		cpp, err := EmitCPP(m)
		if err != nil || !strings.Contains(string(cpp), "KIR data-model target mismatch") {
			t.Fatalf("contract: %v", err)
		}
		if _, err := EmitGo(m, "sample"); err == nil {
			t.Fatal("Go ignored contract")
		}
		m.PointerBits = 0
		if Validate(m) == nil {
			t.Fatal("missing width accepted")
		}
	}
	m := testRecordModule()
	m.DataModel = "unknown"
	if Validate(m) == nil {
		t.Fatal("unknown model accepted")
	}
}
