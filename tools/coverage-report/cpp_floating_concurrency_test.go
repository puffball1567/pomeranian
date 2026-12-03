package main

import (
	"strings"
	"testing"
)

func TestCPPSourceFloatingConcurrency(t *testing.T) {
	n := 0
	for _, row := range cppSourceCatalog() {
		if strings.Contains(row.Scope, cppFloatingConcurrencyScope) {
			n++
			if row.Status != syntaxPartial {
				t.Fatal("floating communication does not close a complete feature goal", row.ID)
			}
		}
	}
	if n != 8 {
		t.Fatal("missing floating communication scopes", n)
	}
}
