package cppfrontendtest

import "testing"

func TestCPPFrontendLibraryRecordsRejections(t *testing.T) {
	for _, source := range []string{
		`export c function Bad(p:{value:int64}):void{}`,
		`export c function Bad():{}{return {};}`,
		`export function Bad(p:{class:int64}):void{}`,
		`export function Bad(p:{_hidden:int64}):void{}`,
		`export function Bad(p:[0]{has__reserved:int64}):void{}`,
		`export function Bad(p:{nested:{operator:int64}}):void{}`,
		`export function Bad(p:{callback:(x:{v:int64})=>void}):void{}`,
		`export function types():void{} export function Value(p:{x:int64}):void{}`,
		`export function Bad(f:()=>{x:int64}):void{}`,
		`export function Bad(p:[4097]{x:int64}):void{}`,
	} {
		out, d, err := invokeLibrary(t, buildFrontend(t), source)
		if err == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid public record accepted: %s", source)
		}
	}
	// Restricted public names must not constrain private source records or libraries
	// that do not emit record-type declarations.
	for _, source := range []string{
		`export function types():int64{const p={class:7,_hidden:2};return p.class+p._hidden;}`,
		`export function Read():int64{const p={has__reserved:3};return p.has__reserved;}`,
	} {
		out, d, err := invokeLibrary(t, buildFrontend(t), source)
		if err != nil || len(out) == 0 {
			t.Fatalf("private record over-rejected: %v %s", err, d)
		}
	}
}

func TestCPPFrontendLibraryRecordsCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{
		{recordLibrarySource, false},
		{`export function Bad(p:{class:int64}):void{}`, true},
		{`export function types():void{} export function Value(p:{x:int64}):void{}`, true},
	}, true)
}
