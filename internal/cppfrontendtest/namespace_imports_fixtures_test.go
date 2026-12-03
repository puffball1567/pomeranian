package cppfrontendtest

func namespaceImportFiles() map[string]string {
	files := defaultModuleExportFiles("function")
	files["main.kirsrc"] = `import * as API from "./api/index.kirsrc"
import type * as Types from "./types.kirsrc"
import Preferred, * as Defaults from "./defaults/aliases.kirsrc"
import * as Component from "./defaults/component.kirsrc"
import type * as PublicTypes from "./defaults/type_api.kirsrc"
import * as Texts from "std/text"
import * as Numbers from "std/numeric"
const _source_namespace_0:int64=77;
const Width:int64=99;
const Local:int64=API.Count+1;
type Frozen=PublicTypes.default;
type Wire=API.Message;
type Callback=Types.Action;
type QualifiedBound=[Types.Counter(API.Width)]Types.UnsignedByte;
const Fixed:Frozen=API.Bytes;
const Extra:QualifiedBound=[0,1,127,255];
const Folded:string=API.Row.text;
function DefaultsText(value:Types.UnsignedWide=API.U64,text:string=API.Label):string{return text;}
function Shadow(W:int64):int64{return W+1;}
function Evaluate(seed:uint64):{small:Types.SignedByte,short:Types.SignedShort,word:Types.SignedWord,wide:Types.SignedWide,byte:Types.UnsignedByte,half:Types.UnsignedShort,unsignedWord:Types.UnsignedWord,unsignedWide:Types.UnsignedWide,flag:boolean,text:string,label:string,code:Types.SignedShort,bytes:Frozen,original:API.Triple,changed:API.Triple,score:int64,shadow:int64}{
 let copy=API.Values;const original=copy;copy[0]=int64(seed);
 let score=API.L+API.R+API.Left()+API.Right()+API.Offset()+API.Derived+API.Width;
 {const W=7;score+=W;}
 return {small:API.I8,short:API.I16,word:API.I32,wide:API.I64,byte:API.U8,half:API.U16,unsignedWord:API.U32,unsignedWide:API.U64,
 flag:API.Enabled&&(seed%2==0),text:Folded,label:DefaultsText(),code:API.Row.code,bytes:Fixed,original:original,changed:copy,score:score,shadow:Shadow(int64(seed))};
}
function ModuleText(seed:uint64):string{return Texts.join(CopyParts([Texts.trimAscii(" \t"+formatInteger(seed)+" \r\n"),API.Text]),"|");}
function Forward(seed:int64):int64{const callback:Callback=API.Double;return callback(seed)+Defaults.default(seed)+(Preferred(seed)-seed)+int64(mapGet(MakeCounters(uint32(seed)),"a\0b").value)-int64(uint32(seed))+len(Extra)-4;}
function Bounded(seed:int64):int64{return Numbers.clamp(seed,-API.OtherWidth-3,API.OtherWidth+7);}
function CopyParts(parts:Types.Parts):Types.Parts{return parts;}
function MakeCounters(seed:uint32):Types.Counters{let m:Types.Counters=new Map<string,uint32>();return mapSet(m,"a\0b",seed);}
function ComponentText(seed:uint64):string{const message:Wire={code:int16(seed),text:API.Text};return Component.default(message).text;}
function ComponentCode(seed:uint64):int64{const message:Wire={code:int16(seed),text:API.Text};return int64(Component.default(message).code);}
function NamespaceHygiene(seed:uint64):int64{const record:{API:int64}={API:_source_namespace_0};return record.API+Defaults.default();}
function NamespaceConversion(seed:uint64):uint64{const value:Types.Complex=Types.Complex(float32(Types.Real(3)),float32(Types.Real(4)));const re=tryInteger<Types.UnsignedWide>(real(value));const im=tryInteger<Types.UnsignedWide>(imag(value));return re.ok&&im.ok?re.value+im.value:0;}
function result():int64{return Evaluate(1).score;}`
	return files
}

func namespaceImportFreestandingFiles() map[string]string {
	return map[string]string{
		"types.kirsrc": `const N:int64=2;export type Number=int64;export type Pair=[N]Number;`,
		"value.kirsrc": `export const Base:int64=17;export function Sum(v:[2]int64):int64{return v[0]+v[1];}`,
		"main.kirsrc":  `import type * as Types from "./types.kirsrc";import * as Values from "./value.kirsrc";type Pair=Types.Pair;const Data:Pair=[Values.Base,23];function result():Types.Number{return Values.Sum(Data);}`,
	}
}
