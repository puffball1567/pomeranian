package main

import (
	"strings"
	"testing"
)

func TestCPPSourceSequenceAccess(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppSequenceAccessScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("sequence access does not close an entire goal", row.ID)
		}
	}
	if count != 9 {
		t.Fatal("missing sequence access scopes", count)
	}
}
