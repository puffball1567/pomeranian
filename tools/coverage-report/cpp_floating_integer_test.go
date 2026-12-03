package main

import (
	"strings"
	"testing"
)

func TestCPPFloatingIntegerScope(t *testing.T) {
	for _, rows := range [][]backendCapability{cppSourceCatalog(), backendCatalog("cpp")} {
		found := false
		for _, row := range rows {
			if row.ID != "floating-point" || !strings.Contains(row.Scope, "tryInteger") {
				continue
			}
			if row.Status != syntaxPartial || !strings.Contains(row.Scope, "before casting") || strings.Contains(row.Remaining, "float-to-integer conversion") || strings.Contains(row.Remaining, "Float-to-integer conversion") {
				t.Fatal("checked conversion scope/remaining drift", row.ID)
			}
			found = true
		}
		if !found {
			t.Fatal("missing checked floating conversion evidence")
		}
	}
}
