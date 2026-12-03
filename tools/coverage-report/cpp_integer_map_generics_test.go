package main

import (
	"strings"
	"testing"
)

func TestCPPIntegerMapGenericEvidence(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	r, err := collectCPPSurface(root)
	if err != nil {
		t.Fatal(err)
	}
	wanted := map[string]bool{"maps": true, "templates": true, "fixed-arrays": true, "dynamic-arrays": true}
	for _, row := range r.Rows {
		if !wanted[row.ID] {
			continue
		}
		if row.Status != syntaxPartial || !strings.Contains(row.CurrentScope, cppIntegerMapGenericScope) {
			t.Fatal("integer Map generic scope missing or overstated", row.ID)
		}
		for _, want := range cppIntegerMapGenericEvidence() {
			found := false
			for _, got := range row.Evidence {
				found = found || got == want
			}
			if !found {
				t.Fatal("missing generic Map evidence", row.ID, want)
			}
		}
		delete(wanted, row.ID)
	}
	if len(wanted) != 0 {
		t.Fatal("missing generic Map rows", wanted)
	}
}
