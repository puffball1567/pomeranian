package sourcepackages

import "testing"

func TestSemanticVersionPrecedence(t *testing.T) {
	ordered := []string{"1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta",
		"1.0.0-beta", "1.0.0-beta.2", "1.0.0-beta.11", "1.0.0-rc.1",
		"1.0.0-rc.18446744073709551616", "1.0.0", "1.0.1", "1.1.0",
		"2.0.0", "18446744073709551616.0.0"}
	for index, tag := range ordered {
		current := testVersion(t, tag)
		for _, later := range ordered[index+1:] {
			other := testVersion(t, later)
			if current.compare(other) >= 0 || other.compare(current) <= 0 {
				t.Errorf("expected %s to precede %s", tag, later)
			}
		}
	}
	left := testVersion(t, "v1.2.3-rc.2+linux.01")
	right := testVersion(t, "1.2.3-rc.2+darwin.2")
	if left.compare(right) != 0 {
		t.Fatal("build labels changed semantic precedence")
	}
}

func TestInvalidSemanticVersions(t *testing.T) {
	for _, tag := range []string{"", "v1", "1.2", "1.2.03", "01.2.3", "1.2.3-01",
		"1.2.3-", "1.2.3-alpha..1", "1.2.3-rc_1", "1.2.3+", "1.2.3+one+two",
		"1.2.3+linux.", "1.2.3-β", " 1.2.3", "1.2.3\n", "vv1.2.3"} {
		if _, ok := parseVersion(tag); ok {
			t.Errorf("accepted invalid version %q", tag)
		}
	}
}

func TestSemanticVersionRequirements(t *testing.T) {
	for _, tc := range []struct {
		requirement string
		accept      []string
		reject      []string
	}{
		{"*", []string{"1.2.3", "2.0.0+linux"}, []string{"2.0.0-rc.1"}},
		{"1.2.3", []string{"1.2.3", "1.2.3+build"}, []string{"1.2.3-rc.1", "1.2.4"}},
		{"=1.2.3+linux", []string{"1.2.3+linux"}, []string{"1.2.3", "1.2.3+mac"}},
		{"2.0.0-rc.2", []string{"2.0.0-rc.2"}, []string{"2.0.0", "2.0.0-rc.10"}},
		{"^1.2.3", []string{"1.2.3", "1.99.0"}, []string{"1.2.2", "1.3.0-rc.1", "2.0.0"}},
		{"^0.2.3", []string{"0.2.3", "0.2.9"}, []string{"0.2.2", "0.3.0", "1.0.0"}},
		{"^0.0.3-rc.1", []string{"0.0.3-rc.2", "0.0.3"}, []string{"0.0.3-beta", "0.0.4", "0.0.4-rc.1"}},
		{"~1.2.3-rc.1", []string{"1.2.3-rc.2", "1.2.4"}, []string{"1.2.4-preview", "1.3.0"}},
		{">=2.0.0-rc.2 <3.0.0", []string{"2.0.0-rc.10", "2.0.0", "2.1.0"}, []string{"2.0.0-rc.1", "2.1.0-beta", "3.0.0"}},
		{">=2.0.0-rc.1 <2.0.0 || >=1.2.0 <= 1.3.0", []string{"2.0.0-rc.2", "1.3.0"},
			[]string{"1.2.0-rc.1", "1.3.1", "2.0.0", "2.1.0-rc.1"}},
		{">1.0.0 <2.0.0", []string{"1.0.1", "1.9.0+linux"}, []string{"1.0.0", "1.9.0-beta", "2.0.0"}},
	} {
		t.Run(tc.requirement, func(t *testing.T) {
			requirement, err := parseConstraint(tc.requirement)
			if err != nil {
				t.Fatal(err)
			}
			for _, tag := range tc.accept {
				if !requirement.allows(testVersion(t, tag)) {
					t.Errorf("did not accept %s", tag)
				}
			}
			for _, tag := range tc.reject {
				if requirement.allows(testVersion(t, tag)) {
					t.Errorf("unexpectedly accepted %s", tag)
				}
			}
		})
	}
}

func TestInvalidVersionRequirements(t *testing.T) {
	for _, text := range []string{"", " ", "||1.2.3", "1.2.3||", "1.2.3|||2.0.0",
		"1.2.3 || || 2.0.0", "^", ">= >1.2.3", "==1.2.3", "1.2.3, 2.0.0", "latest", "1.x", "1.0.0-"} {
		if _, err := parseConstraint(text); err == nil {
			t.Errorf("accepted invalid requirement %q", text)
		}
	}
}

func testVersion(t *testing.T, tag string) version {
	t.Helper()
	parsed, ok := parseVersion(tag)
	if !ok {
		t.Fatalf("expected a valid version: %q", tag)
	}
	return parsed
}
