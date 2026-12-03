package main

import (
	"strings"
	"testing"
)

func TestCPPDynamicCollectionScope(t *testing.T) {
	for _, rows := range [][]backendCapability{cppSourceCatalog(), backendCatalog("cpp")} {
		found := false
		for _, row := range rows {
			if row.ID != "slices" {
				continue
			}
			found = true
			if row.Status != syntaxPartial || !strings.Contains(row.Scope, "INT64_MIN/MAX") || !strings.Contains(row.Scope, "Array<T>.length") || !strings.Contains(row.Scope, "normal missing results") {
				t.Fatal("dynamic collection scope missing")
			}
		}
		if !found {
			t.Fatal("dynamic array goal missing")
		}
	}
}
