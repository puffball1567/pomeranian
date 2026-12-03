package main

import (
	"strings"
	"testing"
)

func TestCPPSourceRecordCompositionScope(t *testing.T) {
	found := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, "Concrete copyable record intersections A & B") {
			continue
		}
		found++
		for _, s := range []string{"Equal canonical fields collapse once", "96 inputs", "32 operands", "16 direct named bases", "64 merged fields", "no implicit projection/subtyping"} {
			if !strings.Contains(row.Scope, s) {
				t.Fatal(row.ID, s)
			}
		}
		if row.Status != syntaxPartial {
			t.Fatal("record composition does not complete the goal", row.ID)
		}
		if row.ID == "interfaces" && strings.HasPrefix(row.Remaining, "Interface inheritance,") {
			t.Fatal("stale blanket inheritance exclusion")
		}
	}
	if found != 3 {
		t.Fatal("missing source composition", found)
	}
	for _, row := range backendCatalog("cpp") {
		if strings.Contains(row.Scope, "Concrete copyable record intersections A & B") {
			t.Fatal("frontend composition credited as backend implementation", row.ID)
		}
	}
}
