package main

import (
	"strings"
	"testing"
)

func TestCPPSourceNativeControls(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppNativeControlScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("native control composition does not close entire goals", row.ID)
		}
	}
	if count != 14 {
		t.Fatal("missing native-control scopes", count)
	}
}
