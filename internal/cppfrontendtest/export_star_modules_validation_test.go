package cppfrontendtest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func starModuleExportBadFiles() []map[string]string {
	var cases []map[string]string
	for _, source := range []string{
		`export type {Value} from "./base.kirsrc";`,
		`export type {F} from "./base.kirsrc";`,
		`const N:int64=1;export type {N};`,
		`function F():int64{return 1;}export type {F};`,
		`export type {Missing};`,
		`type T=int64;export type {T,T};`,
		`export type T=int64;export type {T};`,
		`export type {T as Alias} from "./base.kirsrc";export {Value as Alias} from "./base.kirsrc";`,
		`export * as Names from "./base.kirsrc";export const Names:int64=1;`,
		`export type * as Names from "./base.kirsrc";export type Names=int64;`,
		`export *;`,
		`export * from "./absent.kirsrc";`,
		`export * from "std/unknown";`,
		`export * from "./bad\0.kirsrc";`,
		`function F():void{export * from "./base.kirsrc";}`,
		`function F():void{export type {T} from "./base.kirsrc";}`,
		`import * as Names from "./base.kirsrc";const Names:int64=1;`,
	} {
		cases = append(cases, map[string]string{"base.kirsrc": starModuleExportTypedOnlyFiles()["base.kirsrc"], "api.kirsrc": source + `export const Marker:int64=42;`, "main.kirsrc": `import {Marker} from "./api.kirsrc";function result():int64{return Marker;}`})
	}
	for _, pair := range [][2]string{
		{`export const N:int64=1;`, `export const N:int64=1;`},
		{`export function F():int64{return 1;}`, `export function F():int64{return 1;}`},
		{`export type T=int64;`, `export type T=int64;`},
		{`export type T=int64;`, `export const T:int64=1;`},
		{`export type T=int64;`, `import type {T as Imported} from "./a.kirsrc";type Derived=Imported;export type {Derived as T};`},
	} {
		cases = append(cases, map[string]string{"a.kirsrc": pair[0], "b.kirsrc": pair[1], "api.kirsrc": `export * from "./a.kirsrc";export * from "./b.kirsrc";export const Marker:int64=42;`, "main.kirsrc": `import {Marker} from "./api.kirsrc";function result():int64{return Marker;}`})
	}
	for _, name := range []string{"Value", "F", "N"} {
		files := starModuleExportTypedOnlyFiles()
		files["main.kirsrc"] = "import {" + name + `} from "./api.kirsrc";function result():int64{return 0;}`
		cases = append(cases, files)
	}
	cases = append(cases,
		map[string]string{"base.kirsrc": starModuleExportTypedOnlyFiles()["base.kirsrc"], "api.kirsrc": `export * from "./base.kirsrc";`, "main.kirsrc": `import {N} from "./api.kirsrc";function result():int64{return 0;}`},
		map[string]string{"api.kirsrc": `export * from "std/text";`, "main.kirsrc": `import {asciiSpace} from "./api.kirsrc";function result():int64{return 0;}`},
		map[string]string{"main.kirsrc": `export * from "./cycle.kirsrc";function result():int64{return 0;}`, "cycle.kirsrc": `export type * from "./main.kirsrc";`},
		map[string]string{"base.kirsrc": `export type T=int64;`, "api.kirsrc": `export * from "./base.kirsrc";const N:int64=T;export const Marker:int64=42;`, "main.kirsrc": `import {Marker} from "./api.kirsrc";function result():int64{return Marker;}`},
		starModuleExportLimitFiles(true),
	)
	return cases
}

func starModuleExportCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	valid := []map[string]string{starModuleExportFiles(false), starModuleExportFiles(true), starModuleExportFreestandingFiles(), starModuleExportTypedOnlyFiles(), starModuleExportLimitFiles(false), {"empty.kirsrc": `export const N:int64=1;`, "api.kirsrc": `export type * from "./empty.kirsrc";export type T=int64;`, "main.kirsrc": `import type {T} from "./api.kirsrc";function result():T{return 42;}`}}
	var inputs []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, files := range starModuleExportBadFiles() {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return inputs
}

func testStarModuleExportRejections(t *testing.T) {
	for i, c := range starModuleExportCompilerInputs(t) {
		if !c.reject {
			continue
		}
		if out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path); err == nil || len(out) != 0 || diag == "" {
			t.Fatal("invalid wildcard/type export accepted", i, err, diag)
		}
	}
	for _, source := range []string{`export * from "./base.kirsrc";`, `type T=int64;export type {T};`} {
		if out, _, err := invoke(t, buildFrontend(t), source+`function result():int64{return 0;}`); err == nil || len(out) != 0 {
			t.Fatal("stdin-only star/type publication admitted")
		}
	}
	dir := writeSourceModules(t, map[string]string{"base.kirsrc": `export function F():int64{return 42;}`, "main.kirsrc": `export * from "./base.kirsrc";`})
	if out, _, err := invoke(t, buildFrontend(t), "", "--source-file", filepath.Join(dir, "main.kirsrc"), "--library"); err == nil || len(out) != 0 {
		t.Fatal("wildcard silently created a native public API")
	}
}

func testStarModuleExportCompilerMemory(t *testing.T) {
	inputs := starModuleExportCompilerInputs(t)
	for i, c := range inputs {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d compiler inputs: 6 valid star/type-list graphs and %d rejected ambiguity/scope/kind/path/cycle/budget cases", len(inputs), len(inputs)-6)
}
