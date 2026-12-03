package main

import (
	"strings"
	"testing"
)

func TestCPPSourceTextBase64(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppTextBase64Scope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("Base64 conversion does not close an entire goal", row.ID)
		}
	}
	if count != 8 {
		t.Fatal("missing Base64 conversion scopes", count)
	}
}
