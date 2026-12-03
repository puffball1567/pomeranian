package main

import (
	"strings"
	"testing"
)

func TestCPPSourceStaticGenericMethods(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppStaticGenericMethodScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("generic static methods do not close an entire goal", row.ID)
		}
	}
	if count != 4 {
		t.Fatal("missing generic static method scopes", count)
	}
}
