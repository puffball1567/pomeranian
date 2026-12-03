package main

import (
	"strings"
	"testing"
)

func TestCPPGenericUpdatesScope(t *testing.T) {
	for _, source := range []bool{true, false} {
		rows := backendCatalog("cpp")
		if source {
			rows = cppSourceCatalog()
		}
		found := 0
		for _, row := range rows {
			if !strings.Contains(row.Scope, cppGenericUpdateScope) {
				continue
			}
			found++
			if row.Status != syntaxPartial {
				t.Fatal("constrained updates do not close the complete goal", row.ID)
			}
			if source != strings.Contains(row.Scope, "1,280-pair ten-type source-import matrix") {
				t.Fatal("source and KIR evidence conflated", row.ID)
			}
			if strings.Contains(row.Scope, "Generic record signatures, aggregate updates,") {
				t.Fatal("stale blanket aggregate-update limit", row.ID)
			}
		}
		if found != 3 {
			t.Fatal("missing constrained update scope", source, found)
		}
	}
}
