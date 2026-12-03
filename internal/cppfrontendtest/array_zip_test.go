package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendArrayZip(t *testing.T) {
	checkArrayEditFixture(t, "array_zip", "array-zip-exact", 1093, "70 80 0 0 1 1 70 80 4162 6 70 80 42\n")
}

func TestCPPFrontendArrayZipRejections(t *testing.T) {
	for _, tc := range []struct{ source, diagnostic string }{
		{`numbers.zip()`, "require two arrays"},
		{`numbers.zipExact(numbers, numbers)`, "require two arrays"},
		{`numbers.zip(false)`, "fixed or owning arrays"},
		{`arrayZip(numbers, owners)`, "copyable value elements"},
		{`numbers.unzip()`, "copyable positional pairs"},
		{`records.unzip()`, "copyable positional pairs"},
		{`triples.unzip()`, "copyable positional pairs"},
		{`arrayUnzip(numbers, numbers)`, "unzip requires one array"},
		{`arrayZip<int64>(numbers, numbers)`, "do not accept type arguments"},
		{`numbers.zip?.(numbers)`, "optional source call requires a callable target"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			const prefix = `function result():int64{
  const numbers:Array<int64>=[42];const owners:Array<Box<int64>>=[box(42)];
  const records:Array<{left:int64,right:boolean}>=[{left:42,right:true}];
  const triples:Array<[int64,boolean,string]>=[[42,true,"x"]];`
			data, diagnostic, err := invoke(t, buildFrontend(t), prefix+tc.source+`;return 42;}`)
			if err == nil || len(data) != 0 || !strings.Contains(diagnostic, tc.diagnostic) {
				t.Fatalf("invalid zip call accepted or misdiagnosed: %v %s %s", err, diagnostic, data)
			}
		})
	}
}
