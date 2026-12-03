package cppfrontendtest

import "strings"

const moduleTypeDefinitions = `const Width:int64=4;
export type SignedByte=int8;export type SignedShort=int16;export type SignedWord=int32;export type SignedWide=int64;
export type UnsignedByte=uint8;export type UnsignedShort=uint16;export type UnsignedWord=uint32;export type UnsignedWide=uint64;
export type ByteTable=[Width]UnsignedByte;
export type Message={code:SignedShort,text:string};
export type Triple=[Width-1]SignedWide;
export type Action=(value:SignedWide)=>SignedWide;
export type Parts=Array<string>;export type Counters=Map<string,uint32>;
export type Real=float64;export type Complex=complex64;
type Secret=boolean;type Count=SignedWide;export {Count as Counter};`

func importedModuleTypeFiles() map[string]string {
	files := localModuleExportFiles()
	files["types.kirsrc"] = moduleTypeDefinitions
	imports := `import type {SignedByte,SignedShort,SignedWord,SignedWide,UnsignedByte,UnsignedShort,UnsignedWord,UnsignedWide,ByteTable as WireBytes,Message as WireMessage} from "./types.kirsrc";`
	config := files["config.kirsrc"]
	for _, pair := range [][2]string{{"I8:int8", "I8:SignedByte"}, {"I16:int16", "I16:SignedShort"}, {"I32:int32", "I32:SignedWord"}, {"I64:int64", "I64:SignedWide"}, {"U8:uint8", "U8:UnsignedByte"}, {"U16:uint16", "U16:UnsignedShort"}, {"U32:uint32", "U32:UnsignedWord"}, {"U64:uint64", "U64:UnsignedWide"}, {"Bytes:[Width]uint8", "Bytes:WireBytes"}, {"Row:{code:int16,text:string}", "Row:WireMessage"}} {
		config = strings.Replace(config, pair[0], pair[1], 1)
	}
	files["config.kirsrc"] = imports + config
	files["derived.kirsrc"] = `import type {Triple as ImportedTriple} from "./types.kirsrc";` + strings.Replace(files["derived.kirsrc"], "type Triple=[Count]int64;", "type Triple=ImportedTriple;", 1)
	files["api/left.kirsrc"] += `export {ByteTable as WireBytes,Message as WireMessage,Action as WireAction,Triple as WireTriple} from "../types.kirsrc";`
	files["api/index.kirsrc"] += `import type {WireBytes,WireMessage,WireAction,WireTriple} from "./left.kirsrc";
export {WireBytes as ByteTable,WireMessage as Message,WireAction as Action,WireTriple as Triple};
export type SourceMessage=WireMessage;`
	root := files["main.kirsrc"]
	root = strings.Replace(root, "type LocalBytes=[Local]uint8;", "type LocalBytes=FrozenBytes;", 1)
	root = strings.Replace(root, "bytes:[Local]uint8,original:[Count]int64,changed:[Count]int64", "bytes:FrozenBytes,original:ImportedTriple,changed:ImportedTriple", 1)
	root = strings.Replace(root, "callback:(value:int64)=>int64", "callback:Handler", 1)
	root = strings.Replace(root, `glue([trim(" \t"+formatInteger(seed)+" \r\n"),Text],"|")`, `glue(CopyParts([trim(" \t"+formatInteger(seed)+" \r\n"),Text]),"|")`, 1)
	root = strings.Replace(root, "+(Public-4);", `+(Public-4)+int64(mapGet(MakeCounters(uint32(seed)),"a\0b").value)-int64(uint32(seed))+len(Extra)-4;`, 1)
	files["main.kirsrc"] = `import {ByteTable as FrozenBytes,Message as WireMessage,Action as Handler,Triple as ImportedTriple} from "./api/index.kirsrc";
import type {Counter as CounterAlias,Parts,Counters} from "./types.kirsrc";
const Width:int64=99;type ImportedBound=[CounterAlias(4)]uint8;const Extra:ImportedBound=[0,1,127,255];
` + root + `
function CopyParts(parts:Parts):Parts{return parts;}
function MakeCounters(seed:uint32):Counters{let m:Counters=new Map<string,uint32>();return mapSet(m,"a\0b",seed);}`
	return files
}

func importedModuleTypeFreestandingFiles() map[string]string {
	return map[string]string{
		"types.kirsrc": `const N:int64=2;export type Number=int64;export type Pair=[N]Number;`,
		"api.kirsrc":   `import type {Number,Pair} from "./types.kirsrc";export {Number as Count,Pair as Values};function Sum(v:Pair):Number{return v[0]+v[1];}export {Sum};`,
		"main.kirsrc":  `import {Count,Values,Sum} from "./api.kirsrc";const N:int64=99;const Data:Values=[17,23];function result():Count{return Sum(Data);}`,
	}
}
