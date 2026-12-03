package main

import (
	"strings"
	"testing"
)

func TestCPPSourceFloatingOwners(t *testing.T) {
	n := 0
	for _, row := range cppSourceCatalog() {
		if strings.Contains(row.Scope, cppFloatingOwnersScope) {
			n++
			if row.Status != syntaxPartial {
				t.Fatal("floating storage does not close a complete feature goal", row.ID)
			}
		}
	}
	if n != 11 {
		t.Fatal("missing floating managed scopes", n)
	}
}
