package main

import (
	"strings"
	"testing"
)

func TestCPPGenericLayoutScope(t *testing.T) {
	for _, source := range []bool{true, false} {
		rows := backendCatalog("cpp")
		if source {
			rows = cppSourceCatalog()
		}
		found := 0
		for _, row := range rows {
			if !strings.Contains(row.Scope, cppGenericLayoutScope) {
				continue
			}
			found++
			if row.Status != syntaxPartial || source != strings.Contains(row.Scope, "100-pair ten-type native matrix") {
				t.Fatal("partial scope or source/backend evidence conflated", row.ID)
			}
		}
		want := 3
		if source {
			want = 4
		}
		if found != want {
			t.Fatal("missing generic layout scopes", source, found)
		}
	}
}
