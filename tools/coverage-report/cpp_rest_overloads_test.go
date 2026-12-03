package main

import (
	"strings"
	"testing"
)

func TestCPPSourceRestOverloadScope(t *testing.T) {
	found := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, "Ordinary non-generic overload groups admit rest candidates") {
			continue
		}
		found++
		for _, s := range []string{"checked once", "fixed candidates only", "96 inputs", "ten full arrays", "no fixed-over-rest priority", "Generic/native overload groups"} {
			if !strings.Contains(row.Scope, s) {
				t.Fatal(row.ID, s)
			}
		}
		if row.Status != syntaxPartial || strings.Contains(row.Remaining, "generic/rest overload groups") {
			t.Fatal("rest groups expand a partial scope", row.ID)
		}
	}
	if found != 4 {
		t.Fatal("missing rest overload scope", found)
	}
	for _, row := range backendCatalog("cpp") {
		if strings.Contains(row.Scope, "Ordinary non-generic overload groups admit rest candidates") {
			t.Fatal("frontend selection credited as backend implementation", row.ID)
		}
	}
}
