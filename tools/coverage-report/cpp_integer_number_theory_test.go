package main

import (
	"strings"
	"testing"
)

func TestCPPSourceIntegerNumberTheory(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppIntegerNumberTheoryScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("midpoint/GCD/LCM do not close an entire goal", row.ID)
		}
	}
	if count != 7 {
		t.Fatal("missing midpoint/GCD/LCM scopes", count)
	}
}
