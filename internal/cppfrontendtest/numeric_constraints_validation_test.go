package cppfrontendtest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func numericConstraintCompilerInputs(t *testing.T) []standardTextCompilerInput {
	valid := []map[string]string{numericConstraintFiles()}
	for _, s := range []string{
		`function F<T extends number = int64>(x:T):T{return -x;}function result():int64{const f=F;return f(-42);}`,
		`function F<T extends floating = float64>(x:T):T{return x+x;}function result():int64{const f=F;return f(21.0)==42.0?42:0;}`,
		`function F<T extends number>(x:T):T{return x+x;}function G<U extends floating>(x:U):U{return F(x);}function result():int64{return G(float32(21.0))==float32(42.0)?42:0;}`,
	} {
		valid = append(valid, map[string]string{"main.kirsrc": s})
	}
	var cases []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, s := range []string{
		`function F<T extends number>(a:T,b:T):T{return a%b;}function result():int64{return 0;}`,
		`function F<T extends floating>(a:T):T{return ~a;}function result():int64{return 0;}`,
		`function F<T extends number>(a:T,b:T):T{return a&b;}function result():int64{return 0;}`,
		`function F<T extends number>(a:T,b:T):boolean{return a&&b;}function result():int64{return 0;}`,
		`function F<T extends number>(a:T):T{return a;}function result():int64{F("x");return 0;}`,
		`function F<T extends number>(a:T):T{return a;}function result():int64{F(true);return 0;}`,
		`function F<T extends floating>(a:T):T{return a;}function result():int64{return F(42);}`,
		`function F<T extends floating = int64>(a:T):T{return a;}function result():int64{return 0;}`,
		`function F<T extends number = string>(a:T):T{return a;}function result():int64{return 0;}`,
		`function F<T extends floating>(a:T):T{return a;}function G<U extends number>(a:U):U{return F(a);}function result():int64{return 0;}`,
		`function F<T extends number>(a:T):T{return a;}function G<U extends ordered>(a:U):U{return F(a);}function result():int64{return 0;}`,
		`function F<T extends integer>(a:T):T{return a;}function G<U extends number>(a:U):U{return F(a);}function result():int64{return 0;}`,
		`function F<T extends number>(a:T):T{return a;}function result():int64{F(box(1));return 0;}`,
		`function F<T extends number>(a:T):T{return a;}function result():int64{F([1,2]);return 0;}`,
		`function F<T extends number>(a:T,b:T):T{return a+b;}function result():int64{return F(int32(1),int64(2));}`,
		`function F<T extends floating>(a:T):T{return a;}function result():int64{const f:(x:int64)=>int64=F;return 0;}`,
	} {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return cases
}

func testNumericConstraintMemory(t *testing.T) {
	cases := numericConstraintCompilerInputs(t)
	for i, c := range cases {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d compiler inputs: four accepted and %d normally rejected", len(cases), len(cases)-4)
}
