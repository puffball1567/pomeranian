package main

import (
	"strings"
	"testing"
)

func TestCPPNativeScalarScope(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppNativeScalarScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("scalar native expansion does not close a whole goal", row.ID)
		}
	}
	if count != 3 {
		t.Fatal("missing scalar native connections", count)
	}
}
