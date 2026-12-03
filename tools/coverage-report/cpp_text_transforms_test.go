package main

import (
	"strings"
	"testing"
)

func TestCPPSourceTextTransforms(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppTextTransformScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("text transforms do not close an entire goal", row.ID)
		}
	}
	if count != 7 {
		t.Fatal("missing text transform scopes", count)
	}
}
