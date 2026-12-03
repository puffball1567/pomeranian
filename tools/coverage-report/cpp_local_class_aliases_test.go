package main

import (
	"strings"
	"testing"
)

func TestCPPSourceLocalClassAliases(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppLocalClassAliasScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("local class qualifiers do not close a stated goal", row.ID)
		}
	}
	if count != 4 {
		t.Fatal("missing local class qualifier source scope", count)
	}
}
