package main

import (
	"strings"
	"testing"
)

func TestCPPLocalRestEvidence(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	r, err := collectCPPSurface(root)
	if err != nil {
		t.Fatal(err)
	}
	wanted := map[string]bool{"rest-parameters": true, "functions": true, "templates": true, "function-pointers": true, "lambda-environments": true, "modules": true}
	for _, row := range r.Rows {
		if !wanted[row.ID] {
			continue
		}
		if row.Status != syntaxPartial || !strings.Contains(row.CurrentScope, cppLocalRestScope) {
			t.Fatal("local rest scope missing or overstated", row.ID)
		}
		for _, want := range cppLocalRestEvidence() {
			found := false
			for _, got := range row.Evidence {
				found = found || got == want
			}
			if !found {
				t.Fatal("local rest evidence missing", row.ID, want)
			}
		}
		delete(wanted, row.ID)
	}
	if len(wanted) != 0 {
		t.Fatal("local rest rows missing", wanted)
	}
}
