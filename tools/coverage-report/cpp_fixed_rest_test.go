package main

import (
	"strings"
	"testing"
)

func TestCPPFixedRestEvidence(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	r, err := collectCPPSurface(root)
	if err != nil {
		t.Fatal(err)
	}
	wanted := map[string]bool{"rest-parameters": true, "templates": true, "functions": true, "overloads": true, "fixed-arrays": true, "dynamic-arrays": true, "modules": true}
	for _, row := range r.Rows {
		if !wanted[row.ID] {
			continue
		}
		if row.Status != syntaxPartial || !strings.Contains(row.CurrentScope, cppFixedRestScope) {
			t.Fatal("fixed rest scope missing or overstated", row.ID)
		}
		for _, want := range cppFixedRestEvidence() {
			found := false
			for _, got := range row.Evidence {
				found = found || got == want
			}
			if !found {
				t.Fatal("fixed rest evidence missing", row.ID, want)
			}
		}
		delete(wanted, row.ID)
	}
	if len(wanted) != 0 {
		t.Fatal("missing fixed rest rows", wanted)
	}
}
