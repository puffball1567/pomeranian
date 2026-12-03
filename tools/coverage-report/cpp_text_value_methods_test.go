package main

import (
	"strings"
	"testing"
)

func TestCPPSourceTextValueMethods(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppTextValueMethodScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("text value methods do not close an entire goal", row.ID)
		}
	}
	if count != 7 {
		t.Fatal("missing text value-method scopes", count)
	}
}
