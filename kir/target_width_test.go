package kir

import (
	"strings"
	"testing"
)

func TestPointerWidthContract(t *testing.T) {
	m := testRecordModule()
	for _, bits := range []uint16{0, 32, 64, 16, 128} {
		m.PointerBits = bits
		err := Validate(m)
		if bits == 16 || bits == 128 {
			if err == nil {
				t.Fatal("invalid width accepted")
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		data, _, err := Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := Decode(data)
		if err != nil || decoded.PointerBits != bits {
			t.Fatalf("width lost: %v", err)
		}
		cpp, err := EmitCPP(decoded)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(cpp), "KIR pointer-width target mismatch") != (bits != 0) {
			t.Fatal("missing target guard")
		}
		if bits != 0 {
			if _, err := EmitGo(decoded, "example"); err == nil {
				t.Fatal("legacy output ignored pointer contract")
			}
		}
	}
}
