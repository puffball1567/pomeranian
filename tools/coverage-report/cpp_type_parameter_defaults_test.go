package main

import (
	"strings"
	"testing"
)

func TestCPPTypeParameterDefaultScope(t *testing.T) {
	found := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, "Declared type parameter defaults use") {
			continue
		}
		found++
		for _, part := range []string{"evidence wins", "Partial explicit lists", "unused declarations", "KIR receives complete type-argument lists", "96 inputs", "Empty ordinary array literals"} {
			if !strings.Contains(row.Scope, part) {
				t.Fatal(row.ID, part)
			}
		}
		if row.Status != syntaxPartial {
			t.Fatal("type defaults do not complete these goals", row.ID)
		}
	}
	if found != 5 {
		t.Fatal("missing source type defaults", found)
	}
	for _, row := range backendCatalog("cpp") {
		if strings.Contains(row.Scope, "Declared type parameter defaults use") {
			t.Fatal("frontend default resolution credited as backend implementation", row.ID)
		}
	}
}
