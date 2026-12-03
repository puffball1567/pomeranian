package cppfrontendtest

import "strings"

func moduleReexportFiles() map[string]string {
	files := moduleExportFiles()
	files["config.kirsrc"] = strings.Replace(files["config.kirsrc"], "export function Offset():int64{return Visible;}", "export function Offset(value:int64=Visible):int64{return value;}export const Double=(value:int64):int64=>value*2;", 1)
	files["api/left.kirsrc"] = `export {I8,I16,I32,I64,U8,U16,U32,U64,Enabled,Width as Size,Text as Caption,Bytes,Row,Offset as Advance,Double as Twice,} from "../config.kirsrc"
export {Count,Values,Label,Derived} from "../derived.kirsrc";
export {Value as L,Left} from "../left.kirsrc";
const Size:int64=99;function Advance():int64{return Size;}`
	files["api/right.kirsrc"] = `export {Value as R,Right} from "../right.kirsrc";export {Width as OtherSize} from ".././config.kirsrc";`
	files["api/index.kirsrc"] = `export {I8,I16,I32,I64,U8,U16,U32,U64,Enabled,Size as Width,Caption as Text,Bytes,Row,Advance as Offset,Twice as Double,Count,Values,Label,Derived,L,Left} from "./left.kirsrc";
export {R,Right,OtherSize} from "./right.kirsrc";
export {trimAscii as trim,join as glue} from "std/text";
export {clamp as bound} from "std/numeric";`
	root := files["main.kirsrc"]
	_, body, _ := strings.Cut(root, "export const Local")
	files["main.kirsrc"] = `import {I8,I16,I32,I64,U8,U16,U32,U64,Enabled,Width as W,Text,Bytes,Row,Offset,Double,Count,Values,Label,Derived,L,Left,R,Right,trim,glue,bound} from "./api/index.kirsrc";
import {OtherSize as DirectWidth} from "./api/index.kirsrc";
export const Local` + body + `
function ModuleText(seed:uint64):string{return glue([trim(" \t"+formatInteger(seed)+" \r\n"),Text],"|");}
function Forward(seed:int64):int64{const callback:(value:int64)=>int64=Double;return callback(seed)+Offset(seed);}
function Bounded(seed:int64):int64{return bound(seed,-DirectWidth-3,DirectWidth+7);}`
	return files
}

func moduleReexportClamp(seed int64) int64 {
	if seed < -7 {
		return -7
	}
	if seed > 11 {
		return 11
	}
	return seed
}
