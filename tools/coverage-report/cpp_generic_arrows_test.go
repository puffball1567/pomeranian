package main

import (
	"strings"
	"testing"
)

func TestCPPGenericArrowScope(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppGenericArrowScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("lexical arrows do not complete the whole goal", row.ID)
		}
		for _, boundary := range []string{"declaration order", "body-only/phantom", "normal checked value ABI", "unproved any"} {
			if !strings.Contains(row.Scope, boundary) {
				t.Fatal("missing lexical metadata boundary", row.ID, boundary)
			}
		}
	}
	if count != 6 {
		t.Fatal("missing lexical-arrow source scopes", count)
	}
	for _, row := range backendCatalog("cpp") {
		if strings.Contains(row.Scope, cppGenericArrowScope) {
			t.Fatal("frontend wiring counted as backend implementation", row.ID)
		}
	}
}
