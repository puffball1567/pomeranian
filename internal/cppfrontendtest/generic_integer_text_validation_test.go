package cppfrontendtest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func genericIntegerTextCompilerInputs(t *testing.T) []standardTextCompilerInput {
	valid := []map[string]string{genericIntegerTextFiles()}
	for _, source := range []string{
		`function F<I extends integer,B extends integer>(a:I,b:B):string{return formatInteger(a,b);}function result():int64{return len(F(int8(-128),uint64(2)));}`,
		`function F<I extends integer>(text:string):I{return parseInteger<I>(text).value;}function result():int64{return F<int64>("42");}`,
		`function F<B extends unsignedInteger>(base:B):boolean{return parseInteger<int8>("-80",base).ok;}function result():int64{return F(uint16(16))?42:0;}`,
	} {
		valid = append(valid, map[string]string{"main.kirsrc": source})
	}
	var cases []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, source := range []string{
		`function F<I>(a:I):string{return formatInteger(a);}`,
		`function F<I extends comparable>(a:I):string{return formatInteger(a);}`,
		`function F<I extends ordered>(a:I):string{return formatInteger(a);}`,
		`function F<I extends number>(a:I):string{return formatInteger(a);}`,
		`function F<I extends floating>(a:I):string{return formatInteger(a);}`,
		`function F<I>(text:string):boolean{return parseInteger<I>(text).ok;}`,
		`function F<I extends number>(text:string):boolean{return parseInteger<I>(text).ok;}`,
		`function F<I extends floating>(text:string):boolean{return parseInteger<I>(text).ok;}`,
		`function F<B>(b:B):string{return formatInteger(1,b);}`,
		`function F<B extends number>(b:B):boolean{return parseInteger<int64>("1",b).ok;}`,
		`function F<B extends floating>(b:B):string{return formatInteger(1,b);}`,
		`function F<I extends integer>(a:I):string{return formatInteger<I>(a);}`,
		`function F<I extends integer>(a:I):string{return formatInteger();}`,
		`function F<I extends integer>(a:I):string{return formatInteger(a,2,3);}`,
		`function F<I extends integer>(a:I):I{return parseInteger<I>(a).value;}`,
		`function F<I extends integer>(a:I):I{return parseInteger<I>("1",true).value;}`,
	} {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source + `function result():int64{return 0;}`})
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return cases
}

func testGenericIntegerTextMemory(t *testing.T) {
	cases := genericIntegerTextCompilerInputs(t)
	for i, c := range cases {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d compiler inputs: four accepted and %d normally rejected", len(cases), len(cases)-4)
}
