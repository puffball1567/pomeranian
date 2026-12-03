package cppfrontendtest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func numericTargetCompilerInputs(t *testing.T) []standardTextCompilerInput {
	valid := []map[string]string{numericTargetFiles()}
	for _, source := range []string{
		`function Cast<F extends floating,S extends number>(a:S,shape:F):F{return F(a);}function result():int64{return Cast(uint64(42),float32(0.0))==float32(42.0)?42:0;}`,
		`function Cast<N extends number,I extends integer>(a:I,shape:N):N{return N(a);}function result():int64{return Cast(uint64(255),int8(0))==int8(-1)?42:0;}`,
		`function Default<F extends floating>(a:F,b:F=F(1)):F{return a+b;}function result():int64{return Default(41.0)==42.0?42:0;}`,
		`function Same<N extends number>(a:N):N{N(a);return N(a);}function result():int64{return Same(42);}`,
	} {
		valid = append(valid, map[string]string{"main.kirsrc": source})
	}
	var cases []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, source := range []string{
		`function Cast<N extends number,S extends number>(a:S):N{return N(a);}`,
		`function Cast<N extends number,F extends floating>(a:F):N{return N(a);}`,
		`function Cast<I extends integer,F extends floating>(a:F):I{return I(a);}`,
		`function Cast<F extends floating,S>(a:S):F{return F(a);}`,
		`function Cast<F extends floating,S extends ordered>(a:S):F{return F(a);}`,
		`function Cast<F extends floating,S extends comparable>(a:S):F{return F(a);}`,
		`function Cast<T,S extends integer>(a:S):T{return T(a);}`,
		`function Cast<T extends ordered,S extends integer>(a:S):T{return T(a);}`,
		`function Cast<T extends comparable,S extends integer>(a:S):T{return T(a);}`,
		`function Cast<F extends floating>(a:string):F{return F(a);}`,
		`function Cast<F extends floating>(a:boolean):F{return F(a);}`,
		`function Cast<N extends number>(a:float64):N{return N(a);}`,
		`function Cast<N extends number>(a:N):N{return N();}`,
		`function Cast<F extends floating>(a:F):F{return F(a,a);}`,
		`function Cast<N extends number>(a:N):N{return N(true);}`,
		`function Cast<I extends integer>(a:float64):I{return I(a);}`,
	} {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source + `function result():int64{return 0;}`})
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return cases
}

func testNumericTargetMemory(t *testing.T) {
	cases := numericTargetCompilerInputs(t)
	for i, c := range cases {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d compiler inputs: five accepted and %d normally rejected", len(cases), len(cases)-5)
}
