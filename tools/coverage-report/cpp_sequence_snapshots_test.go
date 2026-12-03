package main

import (
	"strings"
	"testing"
)

func TestCPPSourceSequenceSnapshots(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppSequenceSnapshotScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("sequence snapshots do not close an entire goal", row.ID)
		}
	}
	if count != 10 {
		t.Fatal("missing snapshot scopes", count)
	}
}
