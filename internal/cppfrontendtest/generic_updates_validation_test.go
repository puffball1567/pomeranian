package cppfrontendtest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func genericUpdateCompilerInputs(t *testing.T) []standardTextCompilerInput {
	valid := []map[string]string{genericUpdateFiles()}
	for _, source := range []string{
		`function F<T extends integer>(a:T,b:T):T{let xs=[a];xs[0]+=b;return checkedAdd(xs[0],b).value;}function result():int64{return F(20,11);}`,
		`function F<T extends floating>(a:T,b:T):T{let state={value:a};state.value*=b;return state.value;}function result():int64{return F(6.0,7.0)==42.0?42:0;}`,
		`function F<T extends unsignedInteger>(a:T,b:T):T{let state={items:[a]};state.items[0]^=b;return saturatingSub(state.items[0],b);}function result():int64{return int64(F(uint8(42),uint8(0)));}`,
	} {
		valid = append(valid, map[string]string{"main.kirsrc": source})
	}
	var cases []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, source := range []string{
		`function F<T>(a:T,b:T):T{let xs=[a];xs[0]+=b;return xs[0];}function result():int64{return 0;}`,
		`function F<T extends ordered>(a:T,b:T):T{let state={v:a};state.v+=b;return state.v;}function result():int64{return 0;}`,
		`function F<T extends comparable>(a:T,b:T):T{let xs=[a];xs[0]*=b;return xs[0];}function result():int64{return 0;}`,
		`function F<T extends number>(a:T,b:T):T{let xs=[a];xs[0]%=b;return xs[0];}function result():int64{return 0;}`,
		`function F<T extends floating>(a:T,b:T):T{let state={v:a};state.v&=b;return state.v;}function result():int64{return 0;}`,
		`function F<T extends number>(a:T):T{const xs=[a];xs[0]+=a;return xs[0];}function result():int64{return 0;}`,
		`function F<T extends integer>(a:T):T{let xs=[a];xs[1]+=a;return xs[0];}function result():int64{return 0;}`,
		`function F<T extends integer>(a:T):T{let state={v:a};state.v<<=-1;return state.v;}function result():int64{return 0;}`,
		`function F<T extends number>(a:T,b:T):T{return checkedAdd(a,b).value;}function result():int64{return 0;}`,
		`function F<T extends floating>(a:T,b:T):T{return saturatingMul(a,b);}function result():int64{return 0;}`,
		`function F<T>(a:T,b:T):T{return checkedSub(a,b).value;}function result():int64{return 0;}`,
		`function F<T extends ordered>(a:T,b:T):T{return saturatingAdd(a,b);}function result():int64{return 0;}`,
		`function F<T extends integer,U extends integer>(a:T,b:U):T{return checkedMul(a,b).value;}function result():int64{return 0;}`,
		`function F<T extends integer>(a:T):T{let xs=[a];xs[0]+=true;return xs[0];}function result():int64{return 0;}`,
		`function F<T extends integer>(a:T):T{let state={v:a};state.v<<=false;return state.v;}function result():int64{return 0;}`,
		`function F<T extends integer>(a:T,b:T):T{return checkedAdd(a).value;}function result():int64{return 0;}`,
	} {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return cases
}

func testGenericUpdateMemory(t *testing.T) {
	cases := genericUpdateCompilerInputs(t)
	for i, c := range cases {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d compiler inputs: four accepted and %d normally rejected", len(cases), len(cases)-4)
}
