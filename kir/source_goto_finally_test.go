package kir

import (
	"slices"
	"strings"
	"testing"
)

func TestKoichiroBoxCleanupSurvivesKIRTransport(t *testing.T) {
	m := ownedArrayInsertModule("dynamic-box-insert")
	f := &m.Functions[3]
	insert := *f.Body[0].Value
	f.Parameters = f.Parameters[:2]
	insert.Arguments[2] = ownedNew(Expression{Op: "constant", Type: TypeI64, Value: "42"})
	marked := ownedDeclare("inserted", insert)
	marked.KoichiroGotoFinally = true
	f.Body = []Statement{marked, ownedReturn(ownedVar("inserted", TypeBool))}

	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if !decoded.NeedsSourceKoichiro() || !slices.Equal(decoded.KoichiroBoxFinallyIDs(), []string{"693634"}) {
		t.Fatal("serialized KIR lost the cleanup obligation")
	}
	code, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if text := string(code); strings.Count(text, "// @goto_finally") != 1 ||
		!strings.Contains(text, "goto kir_box_insert_cleanup;") ||
		!strings.Contains(text, "delete kir_insert_payload_693634;") {
		t.Fatal("generated C++ lost the checked cleanup label or release")
	}
	if err := validateTarget(decoded, BackendGo); err == nil || !strings.Contains(err.Error(), "Koichiro") {
		t.Fatalf("accepted a backend without the required native check: %v", err)
	}
	f.Body[0].Value.Arguments[2] = ownedVar("incoming", OwnedScalarType(TypeI64))
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "@goto_finally requires") {
		t.Fatalf("accepted cleanup of an untracked owner: %v", err)
	}
}
