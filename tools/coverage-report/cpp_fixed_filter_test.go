package main

import (
	"strings"
	"testing"
)

func TestCPPFixedFilterScope(t *testing.T) {
	for _, source := range []bool{false, true} {
		rows := backendCatalog("cpp")
		if source {
			rows = cppSourceCatalog()
		}
		count := 0
		for _, row := range rows {
			if !strings.Contains(row.Scope, cppFixedFilterScope) {
				continue
			}
			count++
			if row.Status != syntaxPartial || source != strings.Contains(row.Scope, "ten complete arrays") {
				t.Fatal("incorrect fixed-filter status/evidence", source, row.ID)
			}
		}
		if count != 4 {
			t.Fatal("missing fixed-filter scope", source, count)
		}
	}
}
