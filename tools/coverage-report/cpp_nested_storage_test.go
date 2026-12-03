package main

import (
	"strings"
	"testing"
)

func TestCPPNestedStorageScope(t *testing.T) {
	for _, source := range []bool{false, true} {
		rows := backendCatalog("cpp")
		if source {
			rows = cppSourceCatalog()
		}
		found := 0
		for _, row := range rows {
			if !strings.Contains(row.Scope, cppNestedStorageScope) {
				continue
			}
			found++
			if row.Status != syntaxPartial || source != strings.Contains(row.Scope, "512-pair twelve-type") {
				t.Fatal("status/evidence conflated", row.ID)
			}
			for _, boundary := range []string{"independently require recursive comparability", "root element parameters", "depth budget", "freestanding allocation"} {
				if !strings.Contains(row.Scope, boundary) {
					t.Fatal("missing storage boundary", row.ID, boundary)
				}
			}
		}
		if found != 4 {
			t.Fatal("missing nested storage scopes", source, found)
		}
	}
}
