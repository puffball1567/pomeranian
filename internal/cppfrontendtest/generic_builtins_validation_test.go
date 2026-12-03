package cppfrontendtest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func genericBuiltinCompilerInputs(t *testing.T) []standardTextCompilerInput {
	valid := []map[string]string{genericBuiltinFiles()}
	for _, source := range []string{
		`function F<T extends integer>(a:T,b:T):T{return min(a,b);}function result():int64{return F(42,43);}`,
		`function F<T extends floating>(a:T):T{return floor(abs(a));}function result():int64{return F(-42.5)==42.0?42:0;}`,
		`function F<T extends unsignedInteger>(a:T):int64{return countLeadingZeros(a)+countTrailingZeros(a);}function result():int64{return F(uint8(0));}`,
	} {
		valid = append(valid, map[string]string{"main.kirsrc": source})
	}
	var cases []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, source := range []string{
		`function F<T>(a:T,b:T):T{return min(a,b);}function result():int64{return 0;}`,
		`function F<T extends ordered>(a:T,b:T):T{return max(a,b);}function result():int64{return 0;}`,
		`function F<T extends comparable>(a:T,b:T):T{return min(a,b);}function result():int64{return 0;}`,
		`function F<T extends integer>(a:T):T{return min(a,300);}function result():int64{return 0;}`,
		`function F<T extends number>(a:T):T{return max(a,0);}function result():int64{return 0;}`,
		`function F<T extends number>(a:T):T{return floor(a);}function result():int64{return 0;}`,
		`function F<T extends integer>(a:T):boolean{return isNaN(a);}function result():int64{return 0;}`,
		`function F<T extends integer>(a:T):int64{return popcount(a);}function result():int64{return 0;}`,
		`function F<T extends signedInteger>(a:T):int64{return countLeadingZeros(a);}function result():int64{return 0;}`,
		`function F<T extends number>(a:T):int64{return countTrailingZeros(a);}function result():int64{return 0;}`,
		`function F<T extends unsignedInteger>(a:T):int64{return popcount(a,a);}function result():int64{return 0;}`,
		`function F<T extends floating>(a:T):T{return abs<T>(a);}function result():int64{return 0;}`,
		`function F<T extends unsignedInteger>(a:T):int64{return popcount<T>(a);}function result():int64{return 0;}`,
		`function F<T extends number>(a:T):T{return min();}function result():int64{return 0;}`,
		`function F<T extends floating>(a:T):T{return round(a,a);}function result():int64{return 0;}`,
		`function F<T extends floating>(a:T):boolean{return isFinite<T>(a);}function result():int64{return 0;}`,
	} {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return cases
}

func testGenericBuiltinMemory(t *testing.T) {
	cases := genericBuiltinCompilerInputs(t)
	for i, c := range cases {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d compiler inputs: four accepted and %d normally rejected", len(cases), len(cases)-4)
}
