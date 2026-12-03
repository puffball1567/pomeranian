package main

import (
	"strings"
	"testing"
)

func TestCPPRestArrowEvidence(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	report, err := collectCPPSurface(root)
	if err != nil {
		t.Fatal(err)
	}
	wanted := map[string]bool{"rest-parameters": true, "functions": true, "templates": true, "function-pointers": true, "lambda-environments": true, "modules": true}
	for _, row := range report.Rows {
		if !wanted[row.ID] {
			continue
		}
		if row.Status != syntaxPartial || !strings.Contains(row.CurrentScope, cppRestArrowScope) {
			t.Fatal("rest arrow scope missing or overstated", row.ID)
		}
		for _, want := range cppRestArrowEvidence() {
			found := false
			for _, got := range row.Evidence {
				found = found || got == want
			}
			if !found {
				t.Fatal("missing rest arrow evidence", row.ID, want)
			}
		}
		delete(wanted, row.ID)
	}
	if len(wanted) != 0 {
		t.Fatal("missing rest arrow rows", wanted)
	}
}
