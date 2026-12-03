package main

import (
	"strings"
	"testing"
)

func TestCPPNumericTargetScope(t *testing.T) {
	for _, source := range []bool{true, false} {
		rows := backendCatalog("cpp")
		if source {
			rows = cppSourceCatalog()
		}
		found := 0
		for _, row := range rows {
			if !strings.Contains(row.Scope, cppNumericTargetScope) {
				continue
			}
			found++
			if row.Status != syntaxPartial || source != strings.Contains(row.Scope, "2,276-group source-import matrix") {
				t.Fatal("partial scope or source/backend evidence conflated", row.ID)
			}
		}
		if found != 3 {
			t.Fatal("missing numeric target scope", source, found)
		}
	}
}
