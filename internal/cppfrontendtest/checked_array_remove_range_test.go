package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendCheckedArrayRemoveRange(t *testing.T) {
	checkArrayEditFixture(t, "checked_array_remove_range", "dynamic-extract-range", 2671, "70 80 90 0 2 70 80 90 42\n")
}

func TestCPPFrontendCheckedArrayRemoveRangeRejections(t *testing.T) {
	for _, tc := range []struct{ expression, diagnostic string }{
		{`values.extractRange(0)`, "a start and a count"},
		{`values.eraseRange(0, 1, 2)`, "a start and a count"},
		{`values.extractRange(false, 1)`, "start and count must be fixed-width integers"},
		{`values.eraseRange(0, false)`, "start and count must be fixed-width integers"},
		{`fixed.extractRange(0, 1)`, "requires an Array<T>"},
		{`owners.eraseRange(0, 1)`, "copyable value elements"},
		{`arrayExtractRange<int64>(values, 0, 1)`, "without type arguments"},
		{`values.eraseRange?.(0, 1)`, "optional source call requires a callable target"},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			const prefix = `function result():int64{const values:Array<int64>=[42];const fixed:[1]int64=[42];const owners:Array<Box<int64>>=[box(42)];`
			data, diagnostic, err := invoke(t, buildFrontend(t), prefix+tc.expression+`;return 42;}`)
			if err == nil || len(data) != 0 || !strings.Contains(diagnostic, tc.diagnostic) {
				t.Fatalf("invalid range removal accepted or misdiagnosed: %v %s %s", err, diagnostic, data)
			}
		})
	}
}
