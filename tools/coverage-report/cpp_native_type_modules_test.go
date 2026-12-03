package main

import (
	"strings"
	"testing"
)

func TestCPPNativeTypeModuleEvidence(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	r, err := collectCPPSurface(root)
	if err != nil {
		t.Fatal(err)
	}
	wanted := map[string]bool{"enums": true, "native-classes": true, "modules": true, "function-pointers": true}
	for _, row := range r.Rows {
		if !wanted[row.ID] {
			continue
		}
		if row.Status != syntaxPartial || !strings.Contains(row.CurrentScope, cppNativeTypeModuleScope) {
			t.Fatal("native type publication scope missing/overstated", row.ID)
		}
		for _, want := range cppNativeTypeModuleEvidence() {
			found := false
			for _, got := range row.Evidence {
				found = found || got == want
			}
			if !found {
				t.Fatal("missing native type module evidence", row.ID, want)
			}
		}
		delete(wanted, row.ID)
	}
	if len(wanted) != 0 {
		t.Fatal("native type publication rows missing", wanted)
	}
}
