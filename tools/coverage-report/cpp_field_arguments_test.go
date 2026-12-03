package main

import (
	"strings"
	"testing"
)

func TestCPPSourceFieldArguments(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppFieldArgumentScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("field argument composition does not close entire goals", row.ID)
		}
	}
	if count != 9 {
		t.Fatal("missing field argument scopes", count)
	}
}
