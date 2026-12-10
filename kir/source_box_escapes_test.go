package kir

import (
	"slices"
	"strings"
	"testing"
)

func TestKoichiroBoxEscapeSurvivesKIRTransport(t *testing.T) {
	value := Expression{Op: "constant", Type: TypeI64, Value: "42"}
	marked := ownedDeclare("owner", ownedNew(value))
	marked.KoichiroEscapes = true
	entry := Function{Name: "Entry", Symbol: "entry", Result: TypeI64, ExportC: true,
		Body: []Statement{marked, ownedReturn(ownedRead(ownedVar("owner", marked.Type)))}}
	m := Module{Version: Version, Name: "box_escape", Memory: MemoryHosted, Entry: entry.Symbol, Functions: []Function{entry}}
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if !decoded.NeedsSourceKoichiro() || !slices.Equal(decoded.KoichiroBoxEscapeIDs(), []string{"693634"}) {
		t.Fatal("serialized KIR lost the escape obligation")
	}
	code, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if text := string(code); !strings.Contains(text, "*out = kir_box_escaped_693634; // @escapes") ||
		!strings.Contains(text, "// @owns(*out)\nstatic void kir_box_supply_escape_693634") ||
		!strings.Contains(text, "return kir_box_accept_escape_693634(kir_box_received_693634);") {
		t.Fatal("generated C++ lost one side of the owning hand-off")
	}
	m.Functions[0].Body[0].KoichiroMem = true
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "@escapes requires") {
		t.Fatalf("accepted competing ownership annotations: %v", err)
	}
}
