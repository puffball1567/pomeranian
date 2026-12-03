package main

import (
	"strings"
	"testing"
)

func TestCPPMapReadKeyScope(t *testing.T) {
	for _, rows := range [][]backendCapability{cppSourceCatalog(), backendCatalog("cpp")} {
		count := 0
		for _, row := range rows {
			if !strings.Contains(row.Scope, cppMapReadKeyScope) {
				continue
			}
			count++
			if row.ID != "maps" || row.Status != syntaxPartial {
				t.Fatal("key optimization changed plan accounting", row.ID)
			}
		}
		if count != 1 {
			t.Fatal("missing key-read evidence", count)
		}
	}
}
