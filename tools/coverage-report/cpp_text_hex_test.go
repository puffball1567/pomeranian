package main

import (
	"strings"
	"testing"
)

func TestCPPSourceTextHex(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppTextHexScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("hex conversion does not close an entire goal", row.ID)
		}
	}
	if count != 8 {
		t.Fatal("missing hex conversion scopes", count)
	}
}
