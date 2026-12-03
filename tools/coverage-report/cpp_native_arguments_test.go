package main

import (
	"strings"
	"testing"
)

func TestCPPSourceNativeArguments(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppNativeArgumentScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("native rvalue call arguments do not close whole goals", row.ID)
		}
	}
	if count != 12 {
		t.Fatal("missing native argument scopes", count)
	}
}
