package main

import (
	"strings"
	"testing"
)

func TestCPPDynamicBytesEvidence(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	r, err := collectCPPSurface(root)
	if err != nil {
		t.Fatal(err)
	}
	wanted := map[string]bool{"strings": true, "dynamic-arrays": true}
	for _, row := range r.Rows {
		if !wanted[row.ID] {
			continue
		}
		if row.Status != syntaxPartial || !strings.Contains(row.CurrentScope, cppDynamicBytesScope) {
			t.Fatal("dynamic bytes scope missing or overstated", row.ID)
		}
		for _, want := range cppDynamicBytesEvidence() {
			found := false
			for _, got := range row.Evidence {
				found = found || want == got
			}
			if !found {
				t.Fatal("missing dynamic bytes evidence", row.ID, want)
			}
		}
		delete(wanted, row.ID)
	}
	if len(wanted) != 0 {
		t.Fatal("missing dynamic byte mappings", wanted)
	}
	for _, row := range backendCatalog("go") {
		if strings.Contains(row.Scope, cppDynamicBytesScope) {
			t.Fatal("dynamic byte storage credited to removed Go route")
		}
	}
	count := 0
	for _, row := range backendCatalog("cpp") {
		if strings.Contains(row.Scope, cppDynamicBytesScope) {
			count++
		}
	}
	if count != 2 {
		t.Fatal("missing backend byte scope", count)
	}
	before := []backendCapability{{ID: "strings", Status: syntaxSupported}, {ID: "slices", Status: syntaxPartial}, {ID: "numeric-operations", Status: syntaxUnsupported}}
	connectCPPDynamicBytes(before, false)
	for i, status := range []syntaxStatus{syntaxSupported, syntaxPartial, syntaxUnsupported} {
		if before[i].Status != status {
			t.Fatal("conversion changed goal status", before[i].ID)
		}
	}
}
