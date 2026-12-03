package main

import (
	"strings"
	"testing"
)

func TestCPPSourceFieldReplacement(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppFieldReplacementScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("Box field replacement does not close the full goal", row.ID)
		}
	}
	if count != 10 {
		t.Fatal("missing replacement scopes", count)
	}
}
