package main

import (
	"strings"
	"testing"
)

func TestCPPSourceTerminalSwitch(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppTerminalSwitchScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("terminal returns do not close every goal", row.ID)
		}
	}
	if count != 14 {
		t.Fatal("missing terminal switch scopes", count)
	}
}
