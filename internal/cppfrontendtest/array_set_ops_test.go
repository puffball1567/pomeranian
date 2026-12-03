package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendArraySetOperations(t *testing.T) {
	checkArrayEditFixture(t, "array_set_ops", "array-distinctBy", 512, "70 80 4359 70 90 104 112 124 137 278663 70 90 104 112 124 137 42\n")
}

func TestCPPFrontendArraySetOperationRejections(t *testing.T) {
	for _, tc := range []struct{ source, diagnostic string }{
		{`ints.distinct(0)`, "distinct takes one array"},
		{`ints.union()`, "take two arrays"},
		{`arrayIntersection(ints, ints, ints)`, "take two arrays"},
		{`ints.difference(bits)`, "same element type"},
		{`floats.distinct()`, "supported as Map keys"},
		{`owners.distinct()`, "supported as Map keys"},
		{`ints.distinctBy(FloatKey)`, "valid Map key type"},
		{`ints.distinctBy(maybe)`, "non-null fallback"},
		{`arrayDistinct<int64>(ints)`, "do not accept type arguments"},
		{`ints.union?.(ints)`, "optional source call requires a callable target"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			const prefix = `function FloatKey(value:int64):float64{return float64(value);}
function result():int64{
  const ints:Array<int64>=[42];const bits:Array<boolean>=[true];
  const floats:Array<float64>=[float64(1)];const owners:Array<Box<int64>>=[box(42)];
  let maybe:(value:int64)=>int64=null;`
			data, diagnostic, err := invoke(t, buildFrontend(t), prefix+tc.source+`;return 42;}`)
			if err == nil || len(data) != 0 || !strings.Contains(diagnostic, tc.diagnostic) {
				t.Fatalf("invalid array set call accepted or misdiagnosed: %v %s %s", err, diagnostic, data)
			}
		})
	}
}
