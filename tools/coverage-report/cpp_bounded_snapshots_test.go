package main

import (
	"strings"
	"testing"
)

func TestCPPSourceBoundedSnapshots(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppBoundedSnapshotScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("bounded snapshots do not close entire goals", row.ID)
		}
	}
	if count != 10 {
		t.Fatal("missing bounded snapshot scopes", count)
	}
}
