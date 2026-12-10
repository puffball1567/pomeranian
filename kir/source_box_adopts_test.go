package kir

import (
	"slices"
	"strings"
	"testing"
)

func TestKoichiroAdoptsBoxPushSurvivesKIRTransport(t *testing.T) {
	m := ownedArrayInsertModule("dynamic-box-push")
	f := &m.Functions[3]
	push := *f.Body[0].Value
	f.Parameters = f.Parameters[:1]
	push.Arguments[1] = ownedNew(Expression{Op: "constant", Type: TypeI64, Value: "42"})
	marked := ownedDeclare("inserted", push)
	marked.KoichiroAdopts = true
	f.Body = []Statement{marked, ownedReturn(ownedVar("inserted", TypeBool))}

	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if !decoded.NeedsSourceKoichiro() || !slices.Equal(decoded.KoichiroBoxAdoptionIDs(), []string{"693634"}) {
		t.Fatal("the standalone KIR file lost the adoption obligation")
	}
	code, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if text := string(code); strings.Count(text, "// @adopts(payload)") != 1 ||
		!strings.Contains(text, "kir_push_adopted_box_693634(kir_box_receiver, ") {
		t.Fatal("missing the concrete C++ hand-off")
	}
	if err := validateTarget(decoded, BackendGo); err == nil || !strings.Contains(err.Error(), "Koichiro") {
		t.Fatalf("accepted a backend without the required native check: %v", err)
	}
	f.Body[0].Value.Arguments[1] = ownedVar("incoming", OwnedScalarType(TypeI64))
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "@adopts requires") {
		t.Fatalf("accepted a contract on an existing owner: %v", err)
	}
}
