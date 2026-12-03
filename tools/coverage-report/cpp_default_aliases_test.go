package main

import (
	"strings"
	"testing"
)

func TestCPPDefaultAliasScope(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppDefaultAliasScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("default aliases do not complete the entire goal", row.ID)
		}
		for _, boundary := range []string{"Immutable const", "omitted-argument invocation only", "not redirected", "full-arity requirements", "No new KIR opcode"} {
			if !strings.Contains(row.Scope, boundary) {
				t.Fatal("missing default-alias boundary", row.ID, boundary)
			}
		}
	}
	if count != 6 {
		t.Fatal("missing source default-alias scopes", count)
	}
	for _, row := range backendCatalog("cpp") {
		if strings.Contains(row.Scope, cppDefaultAliasScope) {
			t.Fatal("frontend metadata counted as new backend implementation", row.ID)
		}
	}
}
