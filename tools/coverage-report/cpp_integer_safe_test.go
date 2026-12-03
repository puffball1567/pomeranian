package main

import (
	"strings"
	"testing"
)

func TestCPPSourceIntegerSafe(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppIntegerSafeScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("safe integer operations do not close an entire goal", row.ID)
		}
	}
	if count != 6 {
		t.Fatal("missing safe integer scopes", count)
	}
}
