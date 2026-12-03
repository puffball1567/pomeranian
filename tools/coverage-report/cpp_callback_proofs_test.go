package main

import (
	"strings"
	"testing"
)

func TestCPPCallbackProofScope(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppCallbackProofScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("callable proofs do not complete the goal", row.ID)
		}
		for _, term := range []string{"actual saved pointer", "independent backend proof", "without replaying", "possibly-null", "No new opcode"} {
			if !strings.Contains(row.Scope, term) {
				t.Fatal("missing callable-proof boundary", row.ID, term)
			}
		}
	}
	if count != 6 {
		t.Fatal("missing callable-proof source scopes", count)
	}
	for _, row := range backendCatalog("cpp") {
		if strings.Contains(row.Scope, cppCallbackProofScope) {
			t.Fatal("frontend proofs counted as new backend implementation", row.ID)
		}
	}
}
