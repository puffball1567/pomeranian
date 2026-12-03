package main

import (
	"strings"
	"testing"
)

func TestCPPSourceFloatingNeighbors(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppFloatingNeighborsScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("floating neighbors do not close an entire goal", row.ID)
		}
	}
	if count != 7 {
		t.Fatal("missing floating neighbor scopes", count)
	}
}
