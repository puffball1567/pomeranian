package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendArraySegments(t *testing.T) {
	checkArrayEditFixture(t, "array_segments", "array-windows", 3754, "70 80 90 0 0 70 80 1 2 6785 66 70 80 90 42\n")
}

func TestCPPFrontendArraySegmentRejections(t *testing.T) {
	for _, tc := range []struct{ source, diagnostic string }{
		{`values.chunks()`, "chunks requires a width"},
		{`values.chunks(1, 2)`, "chunks requires a width"},
		{`values.windows(1, 2, 3)`, "optional step"},
		{`values.chunks(false)`, "width and step must be fixed-width integers"},
		{`values.windows(1, float64(1.5))`, "width and step must be fixed-width integers"},
		{`values.windows(1, false)`, "width and step must be fixed-width integers"},
		{`arrayChunks("text", 2)`, "fixed or owning array"},
		{`owners.windows(1)`, "copyable value elements"},
		{`arrayWindows<int64>(values, 2)`, "without type arguments"},
		{`values.chunks?.(1)`, "optional source call requires a callable target"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			const prefix = `function result():int64 {
  const values:Array<int64>=[42];const owners:Array<Box<int64>>=[box(42)];`
			data, diagnostic, err := invoke(t, buildFrontend(t), prefix+tc.source+`;return 42;}`)
			if err == nil || len(data) != 0 || !strings.Contains(diagnostic, tc.diagnostic) {
				t.Fatalf("invalid segment call accepted or misdiagnosed: %v %s %s", err, diagnostic, data)
			}
		})
	}
}
