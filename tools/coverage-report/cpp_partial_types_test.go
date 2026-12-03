package main

import (
	"strings"
	"testing"
)

func TestCPPPartialTypesEvidence(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	r, err := collectCPPSurface(root)
	if err != nil {
		t.Fatal(err)
	}
	wanted := map[string]bool{"templates": true, "functions": true, "function-pointers": true, "lambda-environments": true, "rest-parameters": true, "modules": true, "fixed-arrays": true, "dynamic-arrays": true}
	for _, row := range r.Rows {
		if !wanted[row.ID] {
			continue
		}
		if row.Status != syntaxPartial || !strings.Contains(row.CurrentScope, cppPartialTypesScope) {
			t.Fatal("partial type inference scope missing or overstated", row.ID)
		}
		for _, want := range cppPartialTypesEvidence() {
			found := false
			for _, got := range row.Evidence {
				found = found || want == got
			}
			if !found {
				t.Fatal("partial type evidence missing", row.ID, want)
			}
		}
		delete(wanted, row.ID)
	}
	if len(wanted) != 0 {
		t.Fatal("missing partial type rows", wanted)
	}
	for _, row := range backendCatalog("cpp") {
		if strings.Contains(row.Scope, cppPartialTypesScope) {
			t.Fatal("frontend deduction credited as a new backend opcode", row.ID)
		}
	}
}
