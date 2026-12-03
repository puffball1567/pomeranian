package main

import (
	"strings"
	"testing"
)

func TestCPPNumericConstraintsScope(t *testing.T) {
	for _, source := range []bool{true, false} {
		rows := backendCatalog("cpp")
		want := 3
		if source {
			rows, want = cppSourceCatalog(), 4
		}
		found := 0
		for _, row := range rows {
			if !strings.Contains(row.Scope, cppNumericConstraintScope) {
				continue
			}
			found++
			if row.Status != syntaxPartial {
				t.Fatal("numeric constraints do not close the entire goal", row.ID)
			}
			if source != strings.Contains(row.Scope, "1,097-pair ten-type matrix") {
				t.Fatal("source and KIR evidence conflated", row.ID)
			}
		}
		if found != want {
			t.Fatal("missing numeric scopes", source, found, want)
		}
	}
}
