package cppfrontendtest

import (
	"fmt"
	"strings"
)

const exportConstantText = "owned\x00🐱-012345678901234567890"

func moduleExportFiles() map[string]string {
	return map[string]string{
		"config.kirsrc": `export const Width:int64=4;
export const I8:int8=-128;export const I16:int16=-32768;export const I32:int32=-2147483648;export const I64:int64=-9223372036854775808;
export const U8:uint8=255;export const U16:uint16=65535;export const U32:uint32=4294967295;export const U64:uint64=18446744073709551615;
export const Enabled:boolean=true;
export const Text:string="owned\0🐱-012345678901234567890";
export const Bytes:[Width]uint8=[0,1,127,255];
export const Row:{code:int16,text:string}={code:I16,text:Text};
const Secret:int64=91;export const Visible:int64=Secret+Width;
export function Offset():int64{return Visible;}`,
		"derived.kirsrc": `import {Width as N,Bytes,Row,Visible} from "./config.kirsrc";
export const Count:int64=len(Bytes)-1;
type Triple=[Count]int64;
export const Values:Triple=[int64(Bytes[1]),int64(Bytes[2]),int64(Bytes[3])];
export const Label:string=Row.text+"!";
export const Derived:int64=Visible+Count;`,
		"left.kirsrc":  `import {Visible,Width} from "./config.kirsrc";export const Value:int64=Visible+Width;export function Left():int64{return Value;}`,
		"right.kirsrc": `import {Visible,Width} from "././config.kirsrc";export const Value:int64=Visible-Width;export function Right():int64{return Value;}`,
		"main.kirsrc": `import {I8,I16,I32,I64,U8,U16,U32,U64,Enabled,Width as W,Text,Bytes,Row,Offset} from "./config.kirsrc";
import {Count,Values,Label,Derived} from "./derived.kirsrc";
import {Value as L,Left} from "./left.kirsrc";import {Value as R,Right} from "./right.kirsrc";
export const Local:int64=Count+1;
type LocalBytes=[Local]uint8;
const Fixed:LocalBytes=Bytes;
function Defaults(value:uint64=U64,text:string=Label):string{return text;}
function Shadow(W:int64):int64{return W+1;}
function Evaluate(seed:uint64):{small:int8,short:int16,word:int32,wide:int64,byte:uint8,half:uint16,unsignedWord:uint32,unsignedWide:uint64,flag:boolean,text:string,label:string,code:int16,bytes:[Local]uint8,original:[Count]int64,changed:[Count]int64,score:int64,shadow:int64}{
 let copy=Values;const original=copy;copy[0]=int64(seed);
 let score=L+R+Left()+Right()+Offset()+Derived+W;
 {const W=7;score+=W;}
 return {small:I8,short:I16,word:I32,wide:I64,byte:U8,half:U16,unsignedWord:U32,unsignedWide:U64,
 flag:Enabled&&(seed%2==0),text:Text,label:Defaults(),code:Row.code,bytes:Fixed,original:original,changed:copy,score:score,shadow:Shadow(int64(seed))};
}
function result():int64{return Evaluate(1).score;}`,
	}
}

var moduleExportFields = []string{"small", "short", "word", "wide", "byte", "half", "unsignedWord", "unsignedWide", "flag", "text", "label", "code", "bytes", "original", "changed", "score", "shadow"}

func moduleExportExpected(seed uint64) string {
	var out strings.Builder
	for _, v := range []any{int8(-128), int16(-32768), int32(-2147483648), int64(-9223372036854775808), uint8(255), uint16(65535), uint32(4294967295), uint64(18446744073709551615), seed%2 == 0, exportConstantText, exportConstantText + "!", int16(-32768)} {
		fmt.Fprint(&out, collectionToken(v).token, " ")
	}
	for _, values := range [][]any{{uint8(0), uint8(1), uint8(127), uint8(255)}, {int64(1), int64(127), int64(255)}, {int64(seed), int64(127), int64(255)}} {
		fmt.Fprint(&out, len(values), " ")
		for _, v := range values {
			fmt.Fprint(&out, collectionToken(v).token, " ")
		}
	}
	const width, visible, count = 4, 91 + 4, 4 - 1
	const left, right = visible + width, visible - width
	const score = left + right + left + right + visible + visible + count + width + 7
	fmt.Fprintf(&out, "%d %d \n", uint64(score), uint64(int64(seed)+1))
	return out.String()
}
