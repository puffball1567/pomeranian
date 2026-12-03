package main

import (
	"strings"
	"testing"
)

func TestCPPDynamicValuesScope(t *testing.T) {
	for _, rows := range [][]backendCapability{cppSourceCatalog(), backendCatalog("cpp")} {
		found := 0
		for _, row := range rows {
			if row.ID != "slices" && row.ID != "blocks-conditionals" {
				continue
			}
			found++
			for _, contract := range []string{"exactly one value branch", "declared Array<T> wrappers", "Ownership-bearing conditional trees remain rejected", "ten concrete integer/boolean/string families", "Floats require an explicit comparator/key"} {
				if !strings.Contains(row.Scope, contract) {
					t.Fatal("missing dynamic value contract", row.ID, contract)
				}
			}
			if row.Status != syntaxPartial {
				t.Fatal("dynamic values must not close whole surface goal", row.ID)
			}
			if strings.Contains(row.Remaining, "dynamic-array-valued conditional") || strings.Contains(row.Remaining, "default one-argument dynamic sorting") {
				t.Fatal("implemented dynamic values still marked pending", row.ID)
			}
		}
		if found != 2 {
			t.Fatal("missing dynamic value goals", found)
		}
	}
}
