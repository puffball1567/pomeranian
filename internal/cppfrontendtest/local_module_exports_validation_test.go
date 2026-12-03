package cppfrontendtest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func localModuleExportBadSources() []string {
	return []string{
		`export {Missing};`,
		`const N:int64=1;export {N as X,N as X};`,
		`const N:int64=1;export {N};export {N};`,
		`export const N:int64=1;export {N};`,
		`function A():int64{return 1;}function B():int64{return 2;}export {A as X,B as X};`,
		`export function A():int64{return 1;}function B():int64{return 2;}export {B as A};`,
		`function F(x:int64):int64{return x;}function F(x:int64):int64{return x;}export {F};`,
		`function Identity<T>(x:T):T{return x;}function Identity(x:int64):int64{return x;}export {Identity};`,
		`export {N};function F():int64{const N=1;return N;}`,
		`function F():void{const N=1;export {N};}`,
		`export c {N};const N:int64=1;`,
		`export {N as};const N:int64=1;`,
		`export {N} const N:int64=1;`,
		`export {};`,
		`export {N} from;const N:int64=1;`,
		`export {N};const N:int64=N;`,
		`import {Width as N} from "./config.kirsrc";const N:int64=1;export {N};`,
		`export {Width as N} from "./config.kirsrc";const X:int64=2;export {X as N};`,
		`import {Hidden} from "./config.kirsrc";export {Hidden};`,
		`const N:int64=1;` + strings.Repeat(`export {N};`, 257),
	}
}

func localModuleExportCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	var inputs []standardTextCompilerInput
	for _, files := range []map[string]string{localModuleExportFiles(), localModuleExportFreestandingFiles()} {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, source := range localModuleExportBadSources() {
		dir := writeSourceModules(t, map[string]string{"config.kirsrc": `export const Width:int64=4;const Hidden:int64=99;`, "api.kirsrc": source + `export const Marker:int64=42;`, "main.kirsrc": `import {Marker} from "./api.kirsrc";function result():int64{return Marker;}`})
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return inputs
}

func testLocalModuleExportRejections(t *testing.T) {
	for i, c := range localModuleExportCompilerInputs(t) {
		if !c.reject {
			continue
		}
		if out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path); err == nil || len(out) != 0 || diag == "" {
			t.Fatal("invalid local export accepted", i, err, diag)
		}
	}
	if out, _, err := invoke(t, buildFrontend(t), `const N:int64=1;export {N};function result():int64{return N;}`); err == nil || len(out) != 0 {
		t.Fatal("stdin-only local source publication admitted")
	}
	dir := writeSourceModules(t, map[string]string{"main.kirsrc": `export {F as Alias};function F():int64{return 42;}`})
	if out, _, err := invoke(t, buildFrontend(t), "", "--source-file", filepath.Join(dir, "main.kirsrc"), "--library"); err == nil || len(out) != 0 {
		t.Fatal("local source clause silently created a native public wrapper")
	}
}

func testLocalModuleExportCompilerMemory(t *testing.T) {
	inputs := localModuleExportCompilerInputs(t)
	for i, c := range inputs {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d local-export module compiler inputs: 2 valid graphs and %d invalid publication/scope/type/dependency/budget cases", len(inputs), len(inputs)-2)
}
