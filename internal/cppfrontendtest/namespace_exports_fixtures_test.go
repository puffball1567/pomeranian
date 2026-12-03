package cppfrontendtest

import "strings"

func namespaceExportFiles() map[string]string {
	files := namespaceImportFiles()
	files["facade/values.kirsrc"] = `export * as Values from "../api/index.kirsrc";export * as Defaults from "../defaults/aliases.kirsrc";export * as Component from "../defaults/component.kirsrc";export * as Texts from "std/text";export * as Numbers from "std/numeric";`
	files["facade/types.kirsrc"] = `export type * as Types from "../types.kirsrc";export type * as PublicTypes from "../defaults/type_api.kirsrc";`
	files["facade/left.kirsrc"] = `export * from "./values.kirsrc";export type * from "./types.kirsrc";`
	files["facade/right.kirsrc"] = `export * from "././values.kirsrc";export type * from "./types.kirsrc";`
	files["facade/index.kirsrc"] = `export * from "./left.kirsrc";export * from "./right.kirsrc";`
	files["facade/box.kirsrc"] = `export * as API from "./index.kirsrc";`
	files["facade/default.kirsrc"] = `import {API as Local} from "./box.kirsrc";export {Local as Named};export default Local;`
	root := files["main.kirsrc"]
	_, root, _ = strings.Cut(root, "const _source_namespace_0")
	root = "const _source_namespace_0" + root
	root = strings.NewReplacer("API.", "Bundle.Values.", "Defaults.", "Bundle.Defaults.", "Component.", "Bundle.Component.", "PublicTypes.", "Bundle.PublicTypes.", "Types.", "Bundle.Types.", "Texts.", "Bundle.Texts.", "Numbers.", "Bundle.Numbers.").Replace(root)
	root = strings.ReplaceAll(root, "Preferred(seed)", "Other.Defaults.default(seed)")
	files["main.kirsrc"] = `import Bundle,{Named as Other} from "./facade/default.kirsrc";` + root
	return files
}

func namespaceExportFreestandingFiles() map[string]string {
	return map[string]string{
		"base.kirsrc": `export type Number=int64;export const Base:int64=17;export function Add(value:Number=Base):Number{return value+3;}`,
		"api.kirsrc":  `export * as Values from "./base.kirsrc";`,
		"box.kirsrc":  `import * as Lib from "./api.kirsrc";export default Lib;`,
		"main.kirsrc": `import Lib from "./box.kirsrc";function result():Lib.Values.Number{return Lib.Values.Add()*2;}`,
	}
}

func namespaceExportMixedFiles(generic bool) map[string]string {
	var files map[string]string
	if generic {
		files = moduleGenericFiles(true)
	} else {
		files = moduleOverloadFiles(true)
	}
	files["boxed.kirsrc"] = `export * as API from "./api/index.kirsrc";`
	files["renamed.kirsrc"] = `import {API} from "./boxed.kirsrc";export {API as Shared};export default API;`
	root := files["main.kirsrc"]
	if generic {
		root = strings.Replace(root, `import * as API from "./api/index.kirsrc";`, `import API from "./renamed.kirsrc";`, 1)
	} else {
		root = strings.Replace(root, `import Pick,* as API from "./api/index.kirsrc";`, `import Pick from "./api/index.kirsrc";import {Shared as API} from "./renamed.kirsrc";`, 1)
	}
	files["main.kirsrc"] = root
	return files
}

func namespaceExportLimitFiles(extra bool) map[string]string {
	files := starModuleExportLimitFiles(false)
	if extra {
		files["aliases.kirsrc"] += `export const Last:int64=2;`
	}
	files["boxed.kirsrc"] = `export * as API from "./aliases.kirsrc";`
	files["main.kirsrc"] = `import {API} from "./boxed.kirsrc";function result():int64{return API.N4095;}`
	return files
}

func namespaceExportBadFiles() []map[string]string {
	var cases []map[string]string
	for _, source := range []string{
		`export * as API from "./base.kirsrc";export const API:int64=1;`,
		`export * as API from "./base.kirsrc";export type API=int64;`,
		`export * as API from "./base.kirsrc";export * as API from "./base.kirsrc";`,
		`export * as API;`,
		`export * as API from "./base.kirsrc";function F():int64{return API.N;}`,
		`function F():void{export * as API from "./base.kirsrc";}`,
	} {
		cases = append(cases, map[string]string{"base.kirsrc": `export const N:int64=1;`, "api.kirsrc": source, "main.kirsrc": `import * as API from "./api.kirsrc";function result():int64{return 0;}`})
	}
	for _, source := range []string{
		`function result():int64{return Bundle.Values.Secret;}`,
		`function result():int64{const value=Bundle.Values;return 0;}`,
		`function result():int64{return Bundle.Values["N"];}`,
		`function result():int64{return Bundle.Types.N;}`,
		`function result():int64{return Bundle.Types.F();}`,
		`function result():int64{return Bundle.Types.default();}`,
		`type X=Bundle.Values.SecretType;function result():int64{return 0;}`,
		`function F(Bundle:int64):int64{return Bundle;}function result():int64{return 0;}`,
		`function F<Bundle>(value:Bundle):Bundle{return value;}function result():int64{return 0;}`,
		`function result():int64{let Bundle=1;return Bundle;}`,
	} {
		cases = append(cases, map[string]string{"base.kirsrc": `export const N:int64=1;const Secret:int64=2;type SecretType=boolean;export type Word=int64;export default function F():int64{return 1;}`,
			"api.kirsrc": `export * as Values from "./base.kirsrc";export type * as Types from "./base.kirsrc";`, "main.kirsrc": `import * as Bundle from "./api.kirsrc";` + source})
	}
	for _, middle := range []string{`import type {NS} from "./api.kirsrc";export {NS};`, `export type {NS} from "./api.kirsrc";`, `export type * from "./api.kirsrc";`} {
		cases = append(cases, map[string]string{"base.kirsrc": `export type Word=int64;export const N:int64=1;`, "api.kirsrc": `export * as NS from "./base.kirsrc";`, "filtered.kirsrc": middle, "main.kirsrc": `import {NS} from "./filtered.kirsrc";function result():int64{return NS.N;}`})
	}
	cases = append(cases, namespaceExportLimitFiles(true), map[string]string{"main.kirsrc": `export * as Other from "./other.kirsrc";function result():int64{return 0;}`, "other.kirsrc": `export * as Main from "./main.kirsrc";`})
	// Different defining namespaces with one public name remain ambiguous.
	cases = append(cases, map[string]string{"base.kirsrc": `export const N:int64=1;`, "other.kirsrc": `export const N:int64=2;`, "left.kirsrc": `export * as NS from "./base.kirsrc";`, "right.kirsrc": `export * as NS from "./other.kirsrc";`, "api.kirsrc": `export * from "./left.kirsrc";export * from "./right.kirsrc";`, "main.kirsrc": `import * as API from "./api.kirsrc";function result():int64{return 0;}`})
	return cases
}
