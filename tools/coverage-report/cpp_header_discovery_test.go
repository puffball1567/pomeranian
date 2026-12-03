package main

import "testing"

func TestCPPHeaderDiscoveryScope(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	r, err := collectCPPSurface(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range r.Rows {
		if row.ID == "header-discovery" {
			if row.Status != syntaxPartial {
				t.Fatal("header discovery needs actual source execution evidence")
			}
			expected := append(cppHeaderDiscoveryEvidence(), cppClassDiscoveryEvidence()...)
			expected = append(expected, cppNativeScalarEvidence()...)
			expected = append(expected, cppEnumDiscoveryEvidence()...)
			expected = append(expected, cppEnumOperationsEvidence()...)
			for _, want := range expected {
				found := false
				for _, got := range row.Evidence {
					found = found || got == want
				}
				if !found {
					t.Fatal("header discovery evidence missing", want)
				}
			}
			return
		}
	}
	t.Fatal("header-discovery goal missing")
}
