package main

import (
	"strings"
	"testing"
)

func TestCPPSourceTypeDelimitersScope(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		switch row.ID {
		case "slices", "maps", "portable-generics", "closures-function-values", "named-types", "direct-functions":
			count++
			for _, contract := range []string{"Compact type-closing boundaries", "Identity<Array<int64>>", "source-adjacent >=, >> and >>=", "constant extents", "not allowed nested container shapes"} {
				if !strings.Contains(row.Scope, contract) {
					t.Fatal("missing boundary scope", row.ID, contract)
				}
			}
			if row.Status != syntaxPartial {
				t.Fatal("syntax boundary does not close entire goal", row.ID)
			}
			if strings.Contains(row.Remaining, "compact generic type delimiters") {
				t.Fatal("closed syntax gap still listed", row.ID)
			}
		}
	}
	if count != 6 {
		t.Fatal("missing source contexts", count)
	}
}
