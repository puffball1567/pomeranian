package cppfrontendtest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func defaultModuleExportBadFiles() []map[string]string {
	var cases []map[string]string
	for _, source := range []string{
		`const N:int64=1;export default N;export default N;`,
		`const N:int64=1;export {N as default};export default N;`,
		`export type T=int64;export default T;`,
		`export default Missing;`,
		`export default 1;`,
		`function F():int64{return 1;}export default F();`,
		`export default class C{x:int64;}`,
		`export default function F<T>(x:T):T{return x;}function F(x:int64):int64{return x;}`,
		`export default function F(x:int64):int64{return x;}function F(x:int64):int64{return x;}`,
		`function F():void{const N=1;export default N;}`,
		`const N:int64=1;export default N const X:int64=2;`,
		`export default (x:int64):int64=>x;const _source_default_0:int64=1;export const _source_default_0:int64=2;`,
		`import F from "std/text";`,
		`import default from "./value.kirsrc";`,
		`import {default} from "./value.kirsrc";`,
		`import F,{N as F} from "./value.kirsrc";`,
		`import F from "./value.kirsrc";const F:int64=1;`,
		`import type F from "./value.kirsrc";`,
		`export type {default as T} from "./value.kirsrc";`,
		`const N:int64=1;export {N as default};export {N as default};`,
	} {
		cases = append(cases, map[string]string{"value.kirsrc": `const Value:int64=7;export default Value;export const N:int64=1;`, "api.kirsrc": source + `export const Marker:int64=42;`, "main.kirsrc": `import {Marker} from "./api.kirsrc";function result():int64{return Marker;}`})
	}
	for _, source := range []string{`export default function F():int64{return 1;}`, `type T=int64;export type {T as default};`} {
		cases = append(cases, map[string]string{"value.kirsrc": source, "api.kirsrc": `export * from "./value.kirsrc";export type * from "./value.kirsrc";`, "main.kirsrc": `import Missing from "./api.kirsrc";function result():int64{return 0;}`})
	}
	cases = append(cases,
		map[string]string{"value.kirsrc": `export default function F():int64{return 1;}`, "main.kirsrc": `import {F} from "./value.kirsrc";function result():int64{return 0;}`},
		map[string]string{"main.kirsrc": `import Value from "./other.kirsrc";export default Value;function result():int64{return 0;}`, "other.kirsrc": `import Value from "./main.kirsrc";export default Value;`},
	)
	return cases
}

func defaultModuleExportCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	valid := []map[string]string{defaultModuleExportFiles("named"), defaultModuleExportFiles("function"), defaultModuleExportFiles("arrow"), defaultModuleExportFreestandingFiles(),
		{"value.kirsrc": `export default Value;const Value:uint64=18446744073709551615;`, "main.kirsrc": `import {default as Limit} from "./value.kirsrc";function result():uint64{return Limit;}`},
		{"value.kirsrc": `const _source_default_0:int64=99;export default (x:int64=4):int64=>x+_source_default_0;`, "main.kirsrc": `import Apply from "./value.kirsrc";function result():int64{return Apply();}`},
	}
	var inputs []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, files := range defaultModuleExportBadFiles() {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return inputs
}

func testDefaultModuleExportRejections(t *testing.T) {
	for i, c := range defaultModuleExportCompilerInputs(t) {
		if !c.reject {
			continue
		}
		if out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path); err == nil || len(out) != 0 || diag == "" {
			t.Fatal("invalid default import/export accepted", i, err, diag)
		}
	}
	if out, _, err := invoke(t, buildFrontend(t), `const N:int64=1;export default N;function result():int64{return N;}`); err == nil || len(out) != 0 {
		t.Fatal("stdin-only default publication admitted")
	}
	dir := writeSourceModules(t, map[string]string{"main.kirsrc": `export default function F():int64{return 42;}`})
	if out, _, err := invoke(t, buildFrontend(t), "", "--source-file", filepath.Join(dir, "main.kirsrc"), "--library"); err == nil || len(out) != 0 {
		t.Fatal("default silently created a native public wrapper")
	}
}

func testDefaultModuleExportCompilerMemory(t *testing.T) {
	inputs := defaultModuleExportCompilerInputs(t)
	for i, c := range inputs {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d default module compiler inputs: 6 valid graphs and %d rejected kind/scope/collision/visibility/dependency cases", len(inputs), len(inputs)-6)
}
