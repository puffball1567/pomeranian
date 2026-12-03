package main

import (
	"strings"
	"testing"
)

func TestCPPDynamicExtractScope(t *testing.T) {
	for _, rows := range [][]backendCapability{cppSourceCatalog(), backendCatalog("cpp")} {
		found := 0
		for _, row := range rows {
			if row.ID != "slices" {
				continue
			}
			found++
			for _, contract := range []string{"arrayPop, arrayShift and arrayRemoveAt", "{ok,value,rest}", "eight concrete signed/unsigned index widths", "staged borrow/consume checks", "copy-producing O(n) value APIs"} {
				if !strings.Contains(row.Scope, contract) {
					t.Fatal("missing extraction contract", contract)
				}
			}
			if row.Status != syntaxPartial {
				t.Fatal("three extraction APIs do not complete dynamic arrays")
			}
			if strings.Contains(row.Remaining, "reserve/pop") {
				t.Fatal("implemented pop still listed as pending")
			}
		}
		if found != 1 {
			t.Fatal("missing dynamic array goal")
		}
	}
}
