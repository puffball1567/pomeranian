package main

import (
	"strings"
	"testing"
)

func TestCPPSourceNumericWorkers(t *testing.T) {
	n := 0
	for _, row := range cppSourceCatalog() {
		if strings.Contains(row.Scope, cppNumericWorkersScope) {
			n++
			if row.Status != syntaxPartial {
				t.Fatal("numeric worker expansion does not close a complete feature goal", row.ID)
			}
		}
	}
	if n != 10 {
		t.Fatal("missing numeric worker scopes", n)
	}
}
