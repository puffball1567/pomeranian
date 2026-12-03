package main

import (
	"strings"
	"testing"
)

func TestCPPSourceCapturedOptionalDefaults(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppCapturedOptionalDefaultScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("captured optional defaults do not close an entire goal", row.ID)
		}
	}
	if count != 3 {
		t.Fatal("missing captured optional default scopes", count)
	}
}
