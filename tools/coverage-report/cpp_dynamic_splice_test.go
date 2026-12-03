package main

import (
	"strings"
	"testing"
)

func TestCPPDynamicSpliceScope(t *testing.T) {
	for _, rows := range [][]backendCapability{cppSourceCatalog(), backendCatalog("cpp")} {
		found := 0
		for _, row := range rows {
			if row.ID != "slices" {
				continue
			}
			found++
			for _, contract := range []string{"Dynamic toSpliced", "0..64 exactly typed inserted values", "int64 extrema without signed overflow", "staged owner effects", "Fixed-array splice retains"} {
				if !strings.Contains(row.Scope, contract) {
					t.Fatal("missing splice contract", contract)
				}
			}
			if row.Status != syntaxPartial {
				t.Fatal("dynamic splice does not complete containers")
			}
		}
		if found != 1 {
			t.Fatal("missing dynamic array goal")
		}
	}
}
