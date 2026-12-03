package main

import (
	"strings"
	"testing"
)

func TestCPPSourceLocalTypeAliasScope(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppLocalTypeAliasScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("local aliases do not complete a goal", row.ID)
		}
		if row.ID == "named-types" && strings.Contains(row.Remaining, "generic and local aliases") {
			t.Fatal("stale local-alias limit")
		}
	}
	if count != 3 {
		t.Fatal("missing local alias source scopes", count)
	}
}
