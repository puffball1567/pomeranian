package main

import "testing"

func TestCPPNativeEnumSourceMapping(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	r, err := collectCPPSurface(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range r.Rows {
		if row.ID != "enums" {
			continue
		}
		if row.Status != syntaxPartial || row.Source == "Not specified" || row.CurrentScope != cppNativeEnumScope || len(row.Evidence) != len(cppNativeEnumEvidence()) {
			t.Fatal("native enum scope or execution evidence missing", row)
		}
		return
	}
	t.Fatal("enum row missing")
}
