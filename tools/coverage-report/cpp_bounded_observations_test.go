package main

import (
	"strings"
	"testing"
)

func TestCPPSourceBoundedObservations(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppBoundedObservationScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("temporary pool observations do not close an entire goal", row.ID)
		}
	}
	if count != 10 {
		t.Fatal("missing bounded observation scopes", count)
	}
}
