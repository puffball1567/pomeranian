package cppfrontendtest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func genericStepCompilerInputs(t *testing.T) []standardTextCompilerInput {
	valid := []map[string]string{genericStepFiles()}
	for _, source := range []string{
		`function Step<T extends integer>(a:T):T{let xs=[a];++xs[0];xs[0]--;return xs[0];}function result():int64{return Step(42);}`,
		`function Step<T extends number>(a:T):T{let state={value:a};++state.value;state.value--;return state.value;}function result():int64{return Step(42);}`,
		`function Step<T extends floating>(a:T):T{let x=a;for(let i=0;i<2;++x){++i;}return x;}function result():int64{return Step(float32(40.0))==float32(42.0)?42:0;}`,
	} {
		valid = append(valid, map[string]string{"main.kirsrc": source})
	}
	var cases []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, source := range []string{
		`function Step<T>(a:T):T{let x=a;++x;return x;}`,
		`function Step<T extends comparable>(a:T):T{let x=a;x--;return x;}`,
		`function Step<T extends ordered>(a:T):T{let xs=[a];xs[0]++;return xs[0];}`,
		`function Step<T>(a:T):T{let state={value:a};--state.value;return state.value;}`,
		`function Step<T extends number>(a:T):T{const x=a;x++;return x;}`,
		`function Step<T extends number>(a:T):T{const xs=[a];++xs[0];return xs[0];}`,
		`function Step<T extends number>(a:T):T{const state={value:a};state.value--;return state.value;}`,
		`function Step<T extends number>(a:T):T{let xs=[a];++xs[1];return xs[0];}`,
		`function Step<T extends number>(a:T):T{let state={value:a};state.missing++;return state.value;}`,
		`function Step<T extends number>(a:T):T{let x=a;x+=1;return x;}`,
		`function Step<T extends integer>(a:T):T{let xs=[a];xs[0]-=1;return xs[0];}`,
		`function Step<T extends number>(a:T):T{let x=a;return ++x;}`,
		`function Step<T extends number>(a:T):T{let x=a;return x++;}`,
		`function Step(a:boolean):boolean{let x=a;x++;return x;}`,
		`function Step(a:string):string{let x=a;--x;return x;}`,
		`function Step<T extends number>(a:T):T{let xs=[a];xs++;return a;}`,
	} {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source + `function result():int64{return 0;}`})
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return cases
}

func testGenericStepMemory(t *testing.T) {
	cases := genericStepCompilerInputs(t)
	for i, c := range cases {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d compiler inputs: four accepted and %d normally rejected", len(cases), len(cases)-4)
}
