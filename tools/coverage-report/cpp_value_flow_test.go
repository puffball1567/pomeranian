package main

import (
	"strings"
	"testing"
)

func TestCPPAutomaticValueFlowScope(t *testing.T) {
	for _, source := range []bool{false, true} {
		rows := backendCatalog("cpp")
		if source {
			rows = cppSourceCatalog()
		}
		count := 0
		for _, row := range rows {
			if !strings.Contains(row.Scope, cppAutomaticValueFlowScope) {
				continue
			}
			count++
			if row.Status != syntaxPartial || source != strings.Contains(row.Scope, "complete retained Map/array/record payloads") {
				t.Fatal("value-flow evidence/status", source, row.ID)
			}
			for _, limit := range []string{"universal copy bound", "unbounded parameters", "escaping bound closures", "No new runtime"} {
				if !strings.Contains(row.Scope, limit) {
					t.Fatal("missing automatic value-flow boundary", row.ID, limit)
				}
			}
		}
		if count != 7 {
			t.Fatal("missing automatic value-flow scopes", source, count)
		}
	}
}
