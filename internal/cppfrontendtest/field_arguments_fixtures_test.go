package cppfrontendtest

import (
	"fmt"
	"strings"
)

const fieldArgumentHelpers = `
import cpp {Step} from "argument_trace";
type Packet={left:Box<int64>,right:Box<int64>,enabled:Box<boolean>,tag:int64};
export function Fresh(n:int64):Packet{return {left:box(n),right:box(n+1),enabled:box(n%2==0),tag:n+2};}
export function ViewBox(p:Box<int64>,n:int64):int64{return boxRead(p)+n;}
export function UpdateBox(p:Box<int64>,n:int64):int64{boxWrite(p,boxRead(p)+n);return boxRead(p);}
export function PairFields(a:Box<int64>,b:Box<int64>,n:int64):int64{return boxRead(a)+boxRead(b)+n;}
export function UpdatePair(a:Box<int64>,b:Box<int64>,n:int64):int64{boxWrite(a,boxRead(a)+n);return boxRead(a)+boxRead(b);}
export function Forward(r:Packet,other:Packet,n:int64):int64{return UpdateBox(r.left,Step(3,ViewBox(other.right,n)));}
export function Recurse(r:Packet,n:int64):int64{if(n==0){return boxRead(r.left);}UpdateBox(r.left,Step(4,1));return Recurse(r,n-1);}
export function TakePacket(r:Packet,n:int64):int64{const taken=r;return boxRead(taken.left)+boxRead(taken.right)+taken.tag+n;}
export function FreshFrom(p:Box<int64>,n:int64):Box<int64>{return box(boxRead(p)+n);}
`

const fieldArgumentMain = `
import cpp {Reset,Step,Count,At} from "argument_trace";
import {Fresh,ViewBox,UpdateBox,PairFields,UpdatePair,Forward,Recurse,TakePacket,FreshFrom} from "./fields.kirsrc";
function EvaluateFieldArguments(seed:int64):string{
 Reset();const n=seed%1000;let r=Fresh(n);let s=Fresh(n+10);
 const a=ViewBox(r.left,Step(1,3));const b=UpdateBox(r.left,Step(2,5));const c=Forward(r,s,7);
 const d=PairFields(r.left,r.right,Step(5,11));const e=UpdatePair(r.left,s.right,Step(6,2));const f=Recurse(r,3);
 const g=ViewBox(r.left,Step(7,boxRead(s.left)));let p=box(n+20);const h=ViewBox(p,boxRead(s.right)+Step(8,3));
 const copied=FreshFrom(r.right,Step(9,5));
 const callback=(v:int64):int64=>{let local=Fresh(v);const value=UpdateBox(local.left,Step(10,7));return ViewBox(local.right,Step(11,9))+value;};const callbackValue=callback(n);
 let accumulated=0;for(let i=0;i<3;i++){accumulated+=UpdateBox(r.left,Step(12,1));}
 let switched=0;switch(n%3){case 0:switched=ViewBox(r.right,Step(13,2));break;default:switched=UpdateBox(s.left,Step(14,4));}
 const aliasRead=PairFields(r.right,r.right,Step(15,1));const readonly=Fresh(n+30);const readonlyValue=ViewBox(readonly.left,Step(16,6));
 const lazy=n%2==0?UpdateBox(s.left,Step(17,2)):ViewBox(s.right,Step(18,3));
 const flag=(n%2==0&&ViewBox(r.right,Step(19,0))>0)||(n%2!=0&&ViewBox(s.right,Step(20,0))>0);
 const consumed=TakePacket(r,ViewBox(s.right,Step(21,7)));
 let trace="";for(let i=0;i<Count();i++){trace+=formatInteger(At(i))+",";}
 const values:[18]int64=[a,b,c,d,e,f,g,h,boxRead(copied),callbackValue,accumulated,switched,aliasRead,readonlyValue,lazy,flag?1:0,consumed,Count()];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+trace+"|fields\0";
}function result():int64{return 0;}`

func fieldArgumentFiles() map[string]string {
	var source strings.Builder
	source.WriteString(fieldArgumentMain)
	for _, f := range collectionFixtures()[:9] {
		left, right := f.name+"(seed)", f.name+"(~seed)"
		asInt := func(v string) string { return "int64(" + v + ")" }
		if f.name == "boolean" {
			left, right = "seed>=0", "seed<0"
			asInt = func(v string) string { return "(" + v + "?1:0)" }
		}
		fmt.Fprintf(&source, `
type FieldRecord%s={left:Box<%s>,right:Box<%s>,tag:int64};
function FieldView%s(p:Box<%s>,n:int64):int64{return %s+n;}
function FieldSet%s(p:Box<%s>,value:%s,n:int64):int64{boxWrite(p,value);return %s+n;}
function FieldPair%s(a:Box<%s>,b:Box<%s>,n:int64):int64{return %s+%s+n;}
function TypedFieldArguments%s(seed:int64):[6]int64{
 Reset();const left=%s;const right=%s;let r:FieldRecord%s={left:box(left),right:box(right),tag:seed%%1000};
 const a=FieldView%s(r.left,Step(1,3));const b=FieldSet%s(r.left,right,Step(2,5));const c=FieldPair%s(r.left,r.right,Step(3,7));
 return [a,b,c,%s,%s,Count()];
}`, f.name, f.name, f.name, f.name, f.name, asInt("boxRead(p)"), f.name, f.name, f.name, asInt("boxRead(p)"), f.name, f.name, f.name, asInt("boxRead(a)"), asInt("boxRead(b)"), f.name, left, right, f.name, f.name, f.name, f.name, asInt("boxRead(r.left)"), asInt("boxRead(r.right)"))
	}
	return map[string]string{"main.kirsrc": source.String(), "fields.kirsrc": fieldArgumentHelpers}
}
