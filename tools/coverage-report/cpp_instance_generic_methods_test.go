package main

import (
	"strings"
	"testing"
)

func TestCPPSourceInstanceGenericMethods(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppInstanceGenericMethodScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("instance generic methods do not close an entire goal", row.ID)
		}
	}
	if count != 4 {
		t.Fatal("missing instance generic method scopes", count)
	}
}
