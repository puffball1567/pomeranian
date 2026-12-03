package main

import (
	"strings"
	"testing"
)

func TestCPPSourceBorrowLoops(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppBorrowLoopScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("stable borrows do not close general loop ownership", row.ID)
		}
	}
	if count != 13 {
		t.Fatal("missing borrow loop scopes", count)
	}
}
