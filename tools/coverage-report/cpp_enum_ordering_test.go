package main

import (
	"strings"
	"testing"
)

func TestCPPEnumOrderingEvidence(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	r, err := collectCPPSurface(root)
	if err != nil {
		t.Fatal(err)
	}
	wanted := map[string]bool{"enums": true, "templates": true, "dynamic-arrays": true, "array-algorithms": true, "numeric-library": true}
	for _, row := range r.Rows {
		if !wanted[row.ID] {
			continue
		}
		if row.Status != syntaxPartial || !strings.Contains(row.CurrentScope, cppEnumOrderingScope) {
			t.Fatal("enum ordering scope missing or overstated", row.ID)
		}
		for _, want := range cppEnumOrderingEvidence() {
			found := false
			for _, got := range row.Evidence {
				found = found || got == want
			}
			if !found {
				t.Fatal("enum ordering evidence missing", row.ID, want)
			}
		}
		delete(wanted, row.ID)
	}
	if len(wanted) != 0 {
		t.Fatal("enum ordering rows missing", wanted)
	}
}
