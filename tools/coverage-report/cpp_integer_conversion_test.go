package main

import (
	"strings"
	"testing"
)

func TestCPPSourceIntegerConversion(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppIntegerConversionScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("integer conversion does not close an entire goal", row.ID)
		}
	}
	if count != 7 {
		t.Fatal("missing integer conversion scopes", count)
	}
}
