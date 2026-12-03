package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendArrayBuckets(t *testing.T) {
	checkArrayEditFixture(t, "array_buckets", "array-groupBy", 1253, "70 80 104 112 127 4354 71 70 204 212 227 42\n")
}

func TestCPPFrontendArrayBucketRejections(t *testing.T) {
	for _, tc := range []struct{ expression, diagnostic string }{
		{`items.partition()`, "argument count mismatch"},
		{`items.partition(Key)`, "partition callback must return boolean"},
		{`items.groupBy(FloatKey)`, "Map keys require"},
		{`items.groupBy(BadIndex)`, "callback parameter mismatch"},
		{`items.partition(maybe)`, "non-null fallback"},
		{`empty.groupBy(nullKey)`, "non-null fallback"},
		{`owners.partition(BoxCheck)`, "Box function values require an ownership signature"},
		{`items.groupBy?.(Key)`, "optional source call requires a callable target"},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			const prefix = `function Key(x:int64):int64{return x;}
function FloatKey(x:int64):float64{return float64(x);}
function BadIndex(x:int64, index:int8):int64{return x;}
function BoxCheck(value:Box<int64>):boolean{return true;}
function result():int64{
  const items:Array<int64>=[42];const empty:[0]int64=[];
  let maybe:(x:int64)=>boolean=null; let nullKey:(x:int64)=>int64=null;
  const owners:Array<Box<int64>>=[box(42)];`
			data, diagnostic, err := invoke(t, buildFrontend(t), prefix+tc.expression+`;return 42;}`)
			if err == nil || len(data) != 0 || !strings.Contains(diagnostic, tc.diagnostic) {
				t.Fatalf("invalid array bucketing accepted or misdiagnosed: %v %s %s", err, diagnostic, data)
			}
		})
	}
}
