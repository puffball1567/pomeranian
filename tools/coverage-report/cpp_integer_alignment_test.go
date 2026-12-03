package main

import (
	"strings"
	"testing"
)

func TestCPPSourceIntegerAlignment(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppIntegerAlignmentScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("checked alignment does not close an entire goal", row.ID)
		}
	}
	if count != 7 {
		t.Fatal("missing checked alignment scopes", count)
	}
}
