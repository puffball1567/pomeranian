package main

import (
	"strings"
	"testing"
)

func TestCPPSourceNativeSelection(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppNativeSelectionScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("native owner selection do not close whole goals", row.ID)
		}
	}
	if count != 12 {
		t.Fatal("missing native selection scopes", count)
	}
}
