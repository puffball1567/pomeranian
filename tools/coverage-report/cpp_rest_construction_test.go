package main

import (
	"strings"
	"testing"
)

func TestCPPSourceRestConstruction(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppRestConstructionScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("rest construction does not close an entire goal", row.ID)
		}
		if row.ID == "variadics" && strings.Contains(row.Remaining, "constructor/") {
			t.Fatal("stale constructor-rest restriction")
		}
	}
	if count != 3 {
		t.Fatal("missing rest construction scopes", count)
	}
}
