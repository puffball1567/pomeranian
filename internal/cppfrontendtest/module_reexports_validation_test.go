package cppfrontendtest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func moduleReexportBadFiles() []map[string]string {
	var cases []map[string]string
	for _, declaration := range []string{
		`export {Secret} from "./config.kirsrc";`,
		`export {Absent} from "./config.kirsrc";`,
		`export {Width as N,Visible as N} from "./config.kirsrc";`,
		`export {Width as N} from "./config.kirsrc";export {Visible as N} from "./config.kirsrc";`,
		`export {Width as N} from "./config.kirsrc";export const N:int64=1;`,
		`export {Width as N} from "./config.kirsrc";export function N():int64{return 1;}`,
		`export {Width} from "./absent.kirsrc";`,
		`export {Width} from "./config.kirsrc";const N:int64=Width;`,
		`export {Width} from "./config.kirsrc";type N=[Width]int64;`,
		`export c {Width} from "./config.kirsrc";`,
		`function F():void{export {Width} from "./config.kirsrc";}`,
		`export {} from "./config.kirsrc";`,
		`export {Width} from "./config\0.kirsrc";`,
		`export {Width} from "../config.kirsrc";`,
		`export {Width} from "std/unknown";`,
		`export {asciiSpace} from "std/text";`,
	} {
		cases = append(cases, map[string]string{"config.kirsrc": moduleExportFiles()["config.kirsrc"], "api.kirsrc": declaration + `export const Marker:int64=42;`, "main.kirsrc": `import {Marker} from "./api.kirsrc";function result():int64{return Marker;}`})
	}
	cases = append(cases,
		map[string]string{"main.kirsrc": `export {N} from "./api.kirsrc";function result():int64{return 0;}`, "api.kirsrc": `export {N} from "./main.kirsrc";`},
		map[string]string{"main.kirsrc": `import {N} from "./api.kirsrc";function result():int64{N=2;return N;}`, "api.kirsrc": `export {Width as N} from "./config.kirsrc";`, "config.kirsrc": `export const Width:int64=1;`},
	)
	return cases
}

func moduleReexportCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	var cases []standardTextCompilerInput
	for _, files := range []map[string]string{moduleReexportFiles(), moduleReexportFreestandingFiles()} {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, files := range moduleReexportBadFiles() {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return cases
}

func testModuleReexportRejections(t *testing.T) {
	for i, c := range moduleReexportCompilerInputs(t) {
		if !c.reject {
			continue
		}
		if out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path); err == nil || len(out) != 0 || diag == "" {
			t.Fatal("invalid re-export accepted", i, err, diag)
		}
	}
	if out, _, err := invoke(t, buildFrontend(t), `export {F} from "./api.kirsrc";function result():int64{return 0;}`); err == nil || len(out) != 0 {
		t.Fatal("stdin re-export admitted without a module base")
	}
}

func testModuleReexportCompilerMemory(t *testing.T) {
	cases := moduleReexportCompilerInputs(t)
	for i, c := range cases {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d source-file inputs: accepted re-export graphs and rejected visibility, collision, scope, type, path and dependency cases", len(cases))
}
