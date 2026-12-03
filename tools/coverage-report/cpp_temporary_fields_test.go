package main

import (
	"strings"
	"testing"
)

func TestCPPSourceTemporaryFields(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppTemporaryFieldScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("field borrows do not close entire goals", row.ID)
		}
	}
	if count != 12 {
		t.Fatal("missing field borrow scopes", count)
	}
}
