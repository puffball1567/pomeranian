package main

import (
	"strings"
	"testing"
)

func TestCPPSourceSharedControls(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppSharedControlScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("shared control composition does not close complete goals", row.ID)
		}
	}
	if count != 14 {
		t.Fatal("missing shared-control scopes", count)
	}
}
