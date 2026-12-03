package main

import (
	"strings"
	"testing"
)

func TestCPPSourceCheckedValueMethods(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppCheckedValueMethodScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("checked value methods do not close an entire goal", row.ID)
		}
	}
	if count != 7 {
		t.Fatal("missing checked value method scopes", count)
	}
}
