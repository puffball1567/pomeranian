package main

import (
	"strings"
	"testing"
)

func TestCPPEnumOperationsEvidence(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	r, err := collectCPPSurface(root)
	if err != nil {
		t.Fatal(err)
	}
	remaining := map[string]bool{"enums": true, "native-classes": true, "header-discovery": true, "switch": true}
	for _, row := range r.Rows {
		if !remaining[row.ID] {
			continue
		}
		if row.Status != syntaxPartial || !strings.Contains(row.CurrentScope, cppEnumOperationsScope) {
			t.Fatal("enum operation scope overstated or missing", row.ID)
		}
		for _, want := range cppEnumOperationsEvidence() {
			found := false
			for _, got := range row.Evidence {
				found = found || got == want
			}
			if !found {
				t.Fatal("enum operation evidence missing", row.ID, want)
			}
		}
		delete(remaining, row.ID)
	}
	if len(remaining) > 0 {
		t.Fatal("enum operation rows missing", remaining)
	}
}
