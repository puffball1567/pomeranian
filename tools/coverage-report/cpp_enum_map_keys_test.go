package main

import (
	"strings"
	"testing"
)

func TestCPPEnumMapKeyEvidence(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	r, err := collectCPPSurface(root)
	if err != nil {
		t.Fatal(err)
	}
	wanted := map[string]bool{"enums": true, "maps": true, "dynamic-arrays": true}
	for _, row := range r.Rows {
		if !wanted[row.ID] {
			continue
		}
		if row.Status != syntaxPartial || !strings.Contains(row.CurrentScope, cppEnumMapKeyScope) {
			t.Fatal("enum Map key scope missing or overstated", row.ID)
		}
		for _, want := range cppEnumMapKeyEvidence() {
			found := false
			for _, got := range row.Evidence {
				found = found || got == want
			}
			if !found {
				t.Fatal("missing enum key evidence", row.ID, want)
			}
		}
		delete(wanted, row.ID)
	}
	if len(wanted) != 0 {
		t.Fatal("enum key rows missing", wanted)
	}
}
