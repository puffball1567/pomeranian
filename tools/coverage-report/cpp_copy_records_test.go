package main

import (
	"strings"
	"testing"
)

func TestCPPCopyRecordScope(t *testing.T) {
	for _, source := range []bool{false, true} {
		rows := backendCatalog("cpp")
		if source {
			rows = cppSourceCatalog()
		}
		found := 0
		for _, row := range rows {
			if !strings.Contains(row.Scope, cppCopyRecordScope) {
				continue
			}
			found++
			if row.Status != syntaxPartial || source != strings.Contains(row.Scope, "fourteen full packet arrays") {
				t.Fatal("scope status or source/backend evidence conflated", row.ID)
			}
			for _, boundary := range []string{"Copyability does not imply comparability", "independent element proof", "resource owners", "scoped function references"} {
				if !strings.Contains(row.Scope, boundary) {
					t.Fatal("missing copy boundary", row.ID, boundary)
				}
			}
		}
		if found != 4 {
			t.Fatal("missing copy-record goals", source, found)
		}
	}
}
