package cppfrontendtest

import "strings"

func localModuleExportFiles() map[string]string {
	files := moduleReexportFiles()
	files["config.kirsrc"] = `export {Width,I8,I16,I32,I64,U8,U16,U32,U64,Enabled,Text,Bytes,Row,Visible,Offset,Double,Width as WidthAgain,}
` + strings.ReplaceAll(files["config.kirsrc"], "export ", "")
	files["derived.kirsrc"] = strings.ReplaceAll(files["derived.kirsrc"], "export ", "") + `
export {Count,Values,Label,Derived,Visible as Rebound,Bytes as BytesAgain};`
	for _, pair := range [][2]string{{"left.kirsrc", "Left"}, {"right.kirsrc", "Right"}} {
		files[pair[0]] = strings.ReplaceAll(files[pair[0]], "export ", "") + "export {Value," + pair[1] + "};"
	}
	files["conflicts.kirsrc"] = `export {Width as Public} from "./config.kirsrc";const Public:int64=99;export {Public as PrivateAlias};`
	files["api/index.kirsrc"] = strings.ReplaceAll(files["api/index.kirsrc"], "export {", "import {") + `
import {Public,PrivateAlias} from "../conflicts.kirsrc";
export {I8,I16,I32,I64,U8,U16,U32,U64,Enabled,Width,Text,Bytes,Row,Offset,Double,Count,Values,Label,Derived,L,Left,R,Right,OtherSize,trim,glue,bound,Width as OtherWidth,Public,PrivateAlias};`
	files["main.kirsrc"] = strings.ReplaceAll(files["main.kirsrc"], "export const Local", "const Local")
	files["main.kirsrc"] = strings.Replace(files["main.kirsrc"], "OtherSize as DirectWidth", "OtherWidth as DirectWidth", 1)
	files["main.kirsrc"] = strings.Replace(files["main.kirsrc"], "return callback(seed)+Offset(seed);", "return callback(seed)+Offset(seed)+(PrivateAlias-99)+(Public-4);", 1)
	files["main.kirsrc"] = `import {Public,PrivateAlias} from "./api/index.kirsrc";` + files["main.kirsrc"] + `export {Local as ConfigWidth};`
	return files
}

func localModuleExportFreestandingFiles() map[string]string {
	return map[string]string{
		"config.kirsrc": `export {Base,Width,Add};const Base:int64=17;const Width:int64=3;function Add(value:int64=Base):int64{return value+Width;}`,
		"api.kirsrc":    `export {Base as Start,Width as Count,Add as Apply};import {Base,Width,Add} from "./config.kirsrc";`,
		"main.kirsrc":   `import {Start,Count,Apply} from "./api.kirsrc";const N:int64=Start+Count;export {N as Total};function result():int64{return Apply()+N;}`,
	}
}
