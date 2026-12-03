package main

import (
	"strings"
	"testing"
)

func TestCPPMixedConcatScope(t *testing.T) {
	for _, source := range []bool{false, true} {
		rows := backendCatalog("cpp")
		if source {
			rows = cppSourceCatalog()
		}
		count := 0
		for _, row := range rows {
			if !strings.Contains(row.Scope, cppMixedConcatScope) {
				continue
			}
			count++
			if row.Status != syntaxPartial || source != strings.Contains(row.Scope, "eleven complete arrays") {
				t.Fatal("mixed concat scope/evidence", source, row.ID)
			}
		}
		if count != 4 {
			t.Fatal("missing mixed concat scopes", source, count)
		}
	}
}
