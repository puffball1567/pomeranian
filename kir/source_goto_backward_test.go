package kir

import (
	"strings"
	"testing"
)

func TestKoichiroBackwardLoopSurvivesTransport(t *testing.T) {
	always := Expression{Op: "constant", Type: TypeBool, Value: "true"}
	loop := Statement{Op: "while", Condition: &always, KoichiroGotoBackward: true}
	returned := ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"})
	m := Module{Version: Version, Name: "backward", Entry: "entry", Functions: []Function{
		{Name: "Entry", Symbol: "entry", Result: TypeI64, ExportC: true, Body: []Statement{loop, returned}},
	}}
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if !decoded.NeedsSourceKoichiro() || decoded.KoichiroBackwardLoopCount() != 1 {
		t.Fatal("transport lost the back edge obligation")
	}
	code, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	text := string(code)
	if !strings.Contains(text, "goto kir_backward_done;") || !strings.Contains(text, "goto kir_backward_head; // @goto_backward") {
		t.Fatal("generated C++ lost the pretest or marked back edge")
	}
	if err := validateTarget(decoded, BackendGo); err == nil || !strings.Contains(err.Error(), "Koichiro") {
		t.Fatal("an unchecked backend accepted the loop annotation")
	}

	for name, body := range map[string][]Statement{
		"nested":   {{Op: "block", Body: []Statement{loop}}, returned},
		"multiple": {loop, loop, returned},
		"breaking": {{Op: "while", Condition: &always, KoichiroGotoBackward: true, Body: []Statement{{Op: "break"}}}, returned},
	} {
		t.Run(name, func(t *testing.T) {
			m.Functions[0].Body = body
			if err := Validate(m); err == nil || !strings.Contains(err.Error(), "@goto_backward") {
				t.Fatalf("accepted unsupported control flow: %v", err)
			}
		})
	}
}
