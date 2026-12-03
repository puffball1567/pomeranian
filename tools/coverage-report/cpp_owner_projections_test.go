package main

import (
	"strings"
	"testing"
)

func TestCPPSourceOwnerProjections(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppOwnerProjectionScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("read-only fields do not close an entire goal", row.ID)
		}
	}
	if count != 10 {
		t.Fatal("missing owner projection scopes", count)
	}
}
