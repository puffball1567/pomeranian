package main

import (
	"strings"
	"testing"
)

func TestCPPArgumentContextScope(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppArgumentContextScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("argument context expands partial goals", row.ID)
		}
		for _, contract := range []string{"ten complete arrays", "do not preselect declared type defaults", "Every parameter actually used", "inspect later operands", "copy isolation"} {
			if !strings.Contains(row.Scope, contract) {
				t.Fatal("missing contextual boundary", row.ID, contract)
			}
		}
	}
	if count != 4 {
		t.Fatal("missing source context scopes", count)
	}
	for _, row := range backendCatalog("cpp") {
		if strings.Contains(row.Scope, cppArgumentContextScope) {
			t.Fatal("frontend inference counted as a constructed-KIR capability", row.ID)
		}
	}
}
