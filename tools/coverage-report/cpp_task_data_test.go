package main

import (
	"strings"
	"testing"
)

func TestCPPSourceTaskData(t *testing.T) {
	n := 0
	for _, row := range cppSourceCatalog() {
		if strings.Contains(row.Scope, cppTaskDataScope) {
			n++
			if row.Status != syntaxPartial {
				t.Fatal("copied task data does not close a complete feature goal", row.ID)
			}
		}
	}
	if n != 8 {
		t.Fatal("missing task data scopes", n)
	}
}
