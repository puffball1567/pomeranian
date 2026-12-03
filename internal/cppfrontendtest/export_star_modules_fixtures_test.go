package cppfrontendtest

import (
	"fmt"
	"strings"
)

func starModuleExportFiles(explicitFirst bool) map[string]string {
	files := importedModuleTypeFiles()
	files["api/left.kirsrc"] = `export * from "../config.kirsrc";export * from "../derived.kirsrc";
export type * from "../types.kirsrc";
export {Value as L,Left} from "../left.kirsrc";
export type {ByteTable as WireBytes,Message as WireMessage,Action as WireAction,Triple as WireTriple} from "../types.kirsrc";`
	files["api/right.kirsrc"] = `export * from ".././config.kirsrc";export type * from "../types.kirsrc";
export {Value as R,Right} from "../right.kirsrc";export {Width as OtherSize} from "../config.kirsrc";`
	files["fallback.kirsrc"] = `export const Width:int64=9;export const Text:string="wrong";export type Action=int64;export function Offset():int64{return -1;}`
	stars := `export * from "./left.kirsrc";export * from "./right.kirsrc";export * from "../fallback.kirsrc";
export * from "../conflicts.kirsrc";export * from "std/text";export * from "std/numeric";`
	explicit := `export {Width,Text,Offset,Width as OtherWidth} from "../config.kirsrc";
export {trimAscii as trim,join as glue} from "std/text";export {clamp as bound} from "std/numeric";
export type {ByteTable,Message,Action,Triple} from "../types.kirsrc";
import type {Message as HiddenMessage} from "../types.kirsrc";export type {HiddenMessage as SourceMessage};`
	files["api/index.kirsrc"] = stars + explicit
	if explicitFirst {
		files["api/index.kirsrc"] = explicit + stars
	}
	return files
}

func starModuleExportFreestandingFiles() map[string]string {
	return map[string]string{
		"types.kirsrc":  `export type Number=int64;const N:int64=2;type Pair=[N]Number;export type {Pair};`,
		"values.kirsrc": `import type {Number,Pair} from "./types.kirsrc";export const Base:Number=17;export function Sum(v:Pair):Number{return v[0]+v[1];}`,
		"api.kirsrc":    `export * from "./values.kirsrc";export type * from "./types.kirsrc";`,
		"main.kirsrc":   `import {Number,Pair,Base,Sum} from "./api.kirsrc";const Data:Pair=[Base,23];function result():Number{return Sum(Data);}`,
	}
}

func starModuleExportLimitFiles(extra bool) map[string]string {
	var aliases strings.Builder
	aliases.WriteString("const N:int64=1;")
	for group := 0; group < 16; group++ {
		aliases.WriteString("export {")
		for offset := 0; offset < 256; offset++ {
			fmt.Fprintf(&aliases, "N as N%d,", group*256+offset)
		}
		aliases.WriteString("};")
	}
	api := `export * from "./aliases.kirsrc";`
	if extra {
		api += `export * from "./extra.kirsrc";`
	}
	return map[string]string{"aliases.kirsrc": aliases.String(), "extra.kirsrc": `export const Extra:int64=2;`, "api.kirsrc": api, "main.kirsrc": `import {N4095} from "./api.kirsrc";function result():int64{return N4095;}`}
}

func starModuleExportTypedOnlyFiles() map[string]string {
	return map[string]string{
		"base.kirsrc": `const N:int64=4;export type T=int64;type Bytes=[N]uint8;export type {Bytes};export const Value:int64=9;export function F():int64{return 99;}`,
		"api.kirsrc":  `export type {T as Count} from "./base.kirsrc";export type * from "./base.kirsrc";`,
		"main.kirsrc": `import type {Count,Bytes} from "./api.kirsrc";const xs:Bytes=[0,1,2,3];function result():Count{return len(xs);}`,
	}
}
