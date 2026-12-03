package main

import (
	"strings"
	"testing"
)

func TestCPPSourceChannelData(t *testing.T) {
	n := 0
	for _, row := range cppSourceCatalog() {
		if strings.Contains(row.Scope, cppChannelDataScope) {
			n++
			if row.Status != syntaxPartial {
				t.Fatal("copied channel data does not close an entire feature goal", row.ID)
			}
		}
	}
	if n != 9 {
		t.Fatal("missing channel data scopes", n)
	}
}
