package main

import (
	"strings"
	"testing"
)

func TestCPPGenericIntegerTextScope(t *testing.T) {
	for _, source := range []bool{true, false} {
		rows := backendCatalog("cpp")
		if source {
			rows = cppSourceCatalog()
		}
		found := 0
		for _, row := range rows {
			if !strings.Contains(row.Scope, cppGenericIntegerTextScope) {
				continue
			}
			found++
			want := syntaxPartial
			if !source && row.ID == "strings" {
				want = syntaxUnsupported
			}
			if row.Status != want || source != strings.Contains(row.Scope, "2,240-group format matrix") {
				t.Fatal("partial scope or source/backend evidence conflated", row.ID)
			}
		}
		if found != 3 {
			t.Fatal("missing generic integer text scope", source, found)
		}
	}
}
