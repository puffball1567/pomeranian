package main

import (
	"strings"
	"testing"
)

func TestCPPModuleArrowEvidence(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	report, err := collectCPPSurface(root)
	if err != nil {
		t.Fatal(err)
	}
	wanted := map[string]bool{"templates": true, "functions": true, "function-pointers": true, "lambda-environments": true, "modules": true}
	for _, row := range report.Rows {
		if !wanted[row.ID] {
			continue
		}
		if row.Status != syntaxPartial || !strings.Contains(row.CurrentScope, cppModuleArrowScope) {
			t.Fatal("module arrow scope missing or overstated", row.ID)
		}
		for _, want := range cppModuleArrowEvidence() {
			found := false
			for _, got := range row.Evidence {
				found = found || got == want
			}
			if !found {
				t.Fatal("missing module arrow evidence", row.ID, want)
			}
		}
		delete(wanted, row.ID)
	}
	if len(wanted) != 0 {
		t.Fatal("missing module arrow rows", wanted)
	}
}
