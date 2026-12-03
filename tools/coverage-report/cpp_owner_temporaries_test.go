package main

import (
	"strings"
	"testing"
)

func TestCPPSourceOwnerTemporaries(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppOwnerTemporaryScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("temporary call arguments do not close entire goals", row.ID)
		}
	}
	if count != 12 {
		t.Fatal("missing temporary ownership scopes", count)
	}
}
