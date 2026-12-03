package main

import (
	"strings"
	"testing"
)

func TestCPPSourceLazyOwnerTemporaries(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppLazyOwnerTemporaryScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("temporary arguments do not close an entire goal", row.ID)
		}
	}
	if count != 10 {
		t.Fatal("missing temporary-owner scopes", count)
	}
}
