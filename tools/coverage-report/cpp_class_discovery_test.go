package main

import (
	"strings"
	"testing"
)

func TestCPPClassDiscoveryScope(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if strings.Contains(row.Scope, cppClassDiscoveryScope) {
			count++
			if row.Status != syntaxPartial {
				t.Fatal("class discovery does not close a whole native goal", row.ID)
			}
		}
	}
	if count != 2 {
		t.Fatal("missing class discovery connections", count)
	}
}
