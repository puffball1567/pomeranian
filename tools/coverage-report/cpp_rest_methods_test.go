package main

import (
	"strings"
	"testing"
)

func TestCPPSourceRestMethods(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppRestMethodScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("rest methods do not close an entire goal", row.ID)
		}
		if row.ID == "variadics" && strings.Contains(row.Remaining, "member/") {
			t.Fatal("stale member-rest restriction")
		}
	}
	if count != 4 {
		t.Fatal("missing rest method scopes", count)
	}
}
