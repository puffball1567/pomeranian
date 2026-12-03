package main

import (
	"strings"
	"testing"
)

func TestCPPSourceOwnerFactories(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppOwnerFactoryScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("bounded owner factories do not close whole goals", row.ID)
		}
	}
	if count != 11 {
		t.Fatal("missing owner factory scopes", count)
	}
}
