package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendCheckedArrayReplaceRange(t *testing.T) {
	checkArrayEditFixture(t, "checked_array_replace_range", "dynamic-exchange-range", 4707, "70 80 90 91 0 2695 70 80 90 91 42\n")
}

func TestCPPFrontendCheckedArrayReplaceRangeRejections(t *testing.T) {
	for _, tc := range []struct{ expression, diagnostic string }{
		{`values.replaceRange(0, 1)`, "one segment"},
		{`values.exchangeRange(0, 1, [], [])`, "one segment"},
		{`values.replaceRange(false, 1, [])`, "start and count must be fixed-width integers"},
		{`values.exchangeRange(0, false, [])`, "start and count must be fixed-width integers"},
		{`values.exchangeRange(0, 1, other)`, "segment must be an array of the same element type"},
		{`fixed.replaceRange(0, 1, [])`, "requires an Array<T>"},
		{`owners.exchangeRange(0, 1, [])`, "copyable value elements"},
		{`arrayReplaceRange<int64>(values, 0, 1, [])`, "without type arguments"},
		{`values.replaceRange?.(0, 1, [])`, "optional source call requires a callable target"},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			const prefix = `function result():int64{const values:Array<int64>=[42];const fixed:[1]int64=[42];const other:Array<string>=["else"];const owners:Array<Box<int64>>=[box(42)];`
			data, diagnostic, err := invoke(t, buildFrontend(t), prefix+tc.expression+`;return 42;}`)
			if err == nil || len(data) != 0 || !strings.Contains(diagnostic, tc.diagnostic) {
				t.Fatalf("invalid range replacement accepted or misdiagnosed: %v %s %s", err, diagnostic, data)
			}
		})
	}
}
