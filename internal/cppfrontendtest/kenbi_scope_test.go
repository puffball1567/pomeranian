package cppfrontendtest

import (
	"go-to-nim/internal/kenbigate"
	"strings"
	"testing"
)

type kenbiCheckAxis = kenbigate.Axis
type kenbiFileScope = kenbigate.FileScope

func verifyKenbiFrontendScope(files []string, scopes []kenbiFileScope) (string, error) {
	return kenbigate.ValidateScope(files, scopes)
}

func TestCPPFrontendKenbiOwnershipScope(t *testing.T) {
	files := []string{"a.cpp", "b.cpp"}
	full := func() []kenbiFileScope {
		result := []kenbiFileScope{{File: "a.cpp", Functions: 2}, {File: "b.cpp"}}
		for i := range result {
			result[i].Axes = map[string]kenbiCheckAxis{}
			for _, axis := range []string{"ownership", "bounds", "initialisation"} {
				result[i].Axes[axis] = kenbiCheckAxis{Mode: "file", Checked: result[i].Functions}
			}
		}
		return result
	}
	if _, err := verifyKenbiFrontendScope(files, nil); err == nil {
		t.Fatal("missing scope metadata accepted")
	}
	if summary, err := verifyKenbiFrontendScope(files, full()); err != nil || !strings.Contains(summary, "2 units/2 reported") || !strings.Contains(summary, "ownership,bounds,initialisation") {
		t.Fatal("full frontend scope", summary, err)
	}
	for _, change := range []func([]kenbiFileScope) []kenbiFileScope{
		func(s []kenbiFileScope) []kenbiFileScope { return s[:1] },
		func(s []kenbiFileScope) []kenbiFileScope { return s[:0] },
		func(s []kenbiFileScope) []kenbiFileScope { s[1] = s[0]; return s },
		func(s []kenbiFileScope) []kenbiFileScope { s[0].File = "other.cpp"; return s },
		func(s []kenbiFileScope) []kenbiFileScope { s[0].Functions = -1; return s },
		func(s []kenbiFileScope) []kenbiFileScope { s[0].Axes = nil; return s },
		func(s []kenbiFileScope) []kenbiFileScope {
			s[0].Axes["ownership"] = kenbiCheckAxis{Mode: "functions", Checked: 1, Unchecked: []string{"second"}}
			return s
		},
		func(s []kenbiFileScope) []kenbiFileScope {
			s[0].Axes["ownership"] = kenbiCheckAxis{Mode: "file", Checked: 1}
			return s
		},
	} {
		if _, err := verifyKenbiFrontendScope(files, change(full())); err == nil {
			t.Fatal("incomplete/forged frontend scope accepted")
		}
	}
	for _, axis := range []string{"ownership", "bounds", "initialisation"} {
		for _, invalid := range []kenbiCheckAxis{{Mode: "off"}, {Mode: "functions", Checked: 1}, {Mode: "file", Checked: 1}, {Mode: "file", Checked: 2, Unchecked: []string{"second"}}} {
			scopes := full()
			scopes[0].Axes[axis] = invalid
			if _, err := verifyKenbiFrontendScope(files, scopes); err == nil {
				t.Fatal("missing mandatory axis accepted", axis, invalid)
			}
		}
	}
}
