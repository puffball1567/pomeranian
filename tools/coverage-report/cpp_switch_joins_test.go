package main

import (
	"strings"
	"testing"
)

func TestCPPSourceSwitchJoins(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppSwitchJoinsScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("checked switch transfers do not close every goal", row.ID)
		}
	}
	if count != 14 {
		t.Fatal("missing consuming-switch scopes", count)
	}
}
