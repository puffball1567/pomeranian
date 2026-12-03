package main

import (
	"strings"
	"testing"
)

func TestCPPSourceBorrowSwitch(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppBorrowSwitchScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("borrowing does not close every switch domain", row.ID)
		}
	}
	if count != 14 {
		t.Fatal("missing switch borrowing scopes", count)
	}
}
