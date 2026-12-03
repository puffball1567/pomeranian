package main

import (
	"strings"
	"testing"
)

func TestCPPByteAPIEvidence(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	r, err := collectCPPSurface(root)
	if err != nil {
		t.Fatal(err)
	}
	wanted := map[string]bool{"strings": true, "dynamic-arrays": true, "functions": true, "function-pointers": true, "lambda-environments": true, "modules": true}
	for _, row := range r.Rows {
		if !wanted[row.ID] {
			continue
		}
		if row.Status != syntaxPartial || !strings.Contains(row.CurrentScope, cppByteAPIScope) {
			t.Fatal("byte API scope missing or overstated", row.ID)
		}
		for _, want := range cppByteAPIEvidence() {
			found := false
			for _, got := range row.Evidence {
				found = found || want == got
			}
			if !found {
				t.Fatal("missing byte API evidence", row.ID, want)
			}
		}
		delete(wanted, row.ID)
	}
	if len(wanted) != 0 {
		t.Fatal("missing byte API rows", wanted)
	}
	for _, row := range backendCatalog("cpp") {
		if strings.Contains(row.Scope, cppByteAPIScope) {
			t.Fatal("source convenience credited as new backend opcode", row.ID)
		}
	}
}
