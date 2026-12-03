package main

import (
	"strings"
	"testing"
)

func TestCPPSourceNativeFactories(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppNativeFactoryScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("native-backed factories do not close whole goals", row.ID)
		}
	}
	if count != 12 {
		t.Fatal("missing native factory scopes", count)
	}
}
