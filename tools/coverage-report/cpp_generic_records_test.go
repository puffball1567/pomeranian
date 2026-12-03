package main

import (
	"strings"
	"testing"
)

func TestCPPGenericRecordScope(t *testing.T) {
	for _, source := range []bool{true, false} {
		rows := backendCatalog("cpp")
		if source {
			rows = cppSourceCatalog()
		}
		found := 0
		for _, row := range rows {
			if !strings.Contains(row.Scope, cppGenericRecordScope) {
				continue
			}
			found++
			if row.Status != syntaxPartial || source != strings.Contains(row.Scope, "1,280-pair twelve-type matrix") {
				t.Fatal("partial goal or source/backend evidence conflated", row.ID)
			}
		}
		if found != 4 {
			t.Fatal("missing generic record scopes", source, found)
		}
	}
}
