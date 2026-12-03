package main

import (
	"strings"
	"testing"
)

func TestCPPEnumContainerEvidence(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	r, err := collectCPPSurface(root)
	if err != nil {
		t.Fatal(err)
	}
	wanted := map[string]bool{"enums": true, "dynamic-arrays": true, "maps": true}
	for _, row := range r.Rows {
		if !wanted[row.ID] {
			continue
		}
		if row.Status != syntaxPartial || !strings.Contains(row.CurrentScope, cppEnumContainerScope) {
			t.Fatal("enum container scope missing or overstated", row.ID)
		}
		for _, want := range cppEnumContainerEvidence() {
			found := false
			for _, got := range row.Evidence {
				found = found || got == want
			}
			if !found {
				t.Fatal("missing enum container evidence", row.ID, want)
			}
		}
		delete(wanted, row.ID)
	}
	if len(wanted) != 0 {
		t.Fatal("enum container rows missing", wanted)
	}
}
