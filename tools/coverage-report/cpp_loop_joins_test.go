package main

import (
	"strings"
	"testing"
)

func TestCPPSourceLoopJoins(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppLoopJoinsScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("restoring backedges do not close every loop domain", row.ID)
		}
	}
	if count != 14 {
		t.Fatal("missing restoring-loop scopes", count)
	}
}
