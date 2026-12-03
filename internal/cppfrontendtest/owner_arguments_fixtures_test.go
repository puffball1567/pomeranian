package cppfrontendtest

import (
	"fmt"
	"strings"
)

const ownerArgumentHelpers = ownerProjectionHelpers + `
import cpp {Step} from "argument_trace";
export function Inspect(p:Box<int64>,n:int64):int64{return boxRead(p)+n;}
export function Mutate(p:Box<int64>,n:int64):int64{boxWrite(p,boxRead(p)+n);return boxRead(p);}
export function Drain(p:Box<int64>,n:int64):int64{const taken=p;return boxRead(taken)+n;}
export function InspectRecord(r:Resource,n:int64):int64{return boxRead(r.owner)+r.tag+n;}
export function MutateRecord(r:Resource,n:int64):int64{r.owner=box(boxRead(r.owner)+n);r.tag+=2;return boxRead(r.owner)+r.tag;}
export function DrainRecord(r:Resource,n:int64):int64{const taken=r;return boxRead(taken.owner)+taken.tag+n;}
export function Keep(p:Box<int64>,n:int64):Box<int64>{boxWrite(p,boxRead(p)+n);return p;}
export function Pair(p:Box<int64>,a:int64,b:int64):int64{return boxRead(p)+a+b;}
`
const ownerArgumentMain = `
import cpp {Create,Read,Add} from "counter";
import cpp {Reset,Step,Count,At,Moves} from "argument_trace";
import {Fresh,Inspect,Mutate,Drain,InspectRecord,MutateRecord,DrainRecord,Keep,Pair} from "./owners.kirsrc";
type Counter=CppObject<"native_counter.hpp","native_fixture::Counter">;
function NativePass(c:Counter,n:int64):Counter{Add(c,n);return c;}
function NativeDrain(c:Counter,n:int64):int64{const taken=c;return Read(taken)+n;}
function EvaluateOwnerArguments(seed:int64):string{
 Reset();const n=seed%1000;let p=box(n);let r=Fresh(n+10);
 const a=Inspect(p,Step(1,3));const b=Mutate(p,Step(2,5));const c=InspectRecord(r,Step(3,7));const d=MutateRecord(r,Step(4,11));
 const before=boxRead(p)+Step(5,13);const e=Drain(p,Step(6,17));const f=DrainRecord(r,Step(7,19));
 let q=box(n+20);const kept=Keep(q,Step(8,23));const ordered=Pair(kept,Step(9,1)+Step(10,2),Step(11,3));
 let target=Create(n+30);let other=Create(n+40);const mutateBefore=Moves();Add(target,Read(other)+Step(12,2));const mutateMoves=Moves()-mutateBefore;
 let direct=Create(n+50);const directBefore=Moves();const directResult=NativePass(direct,3);const directMoves=Moves()-directBefore;
 let staged=Create(n+50);const stagedBefore=Moves();const stagedResult=NativePass(staged,Step(13,3));const stagedMoves=Moves()-stagedBefore;
 const consumed=NativeDrain(other,Step(14,5));
 const callback=(v:int64):int64=>{let local=box(v);return Inspect(local,Step(15,7));};const callbackValue=callback(n);
 let trace="";for(let i=0;i<Count();i++){trace+=formatInteger(At(i))+",";}
 const values:[18]int64=[a,b,c,d,before,e,f,boxRead(kept),ordered,Read(target),mutateMoves,Read(directResult),Read(stagedResult),directMoves,stagedMoves,consumed,callbackValue,Count()];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+trace+"|arguments\0";
}function result():int64{return 0;}`

func ownerArgumentFiles() map[string]string {
	var source strings.Builder
	source.WriteString(ownerArgumentMain)
	for _, f := range collectionFixtures()[:9] {
		left, right := f.name+"(seed)", f.name+"(~seed)"
		asInt := func(v string) string { return "int64(" + v + ")" }
		if f.name == "boolean" {
			left, right = "seed>=0", "seed<0"
			asInt = func(v string) string { return "(" + v + "?1:0)" }
		}
		fmt.Fprintf(&source, `
type ArgRecord%s={owner:Box<%s>,tag:int64};
function ReadBox%s(p:Box<%s>,x:int64):int64{return %s+x;}
function DropBox%s(p:Box<%s>,x:int64):int64{const taken=p;return %s+x;}
function ReadRecord%s(r:ArgRecord%s,x:int64):int64{return %s+r.tag+x;}
function DropRecord%s(r:ArgRecord%s,x:int64):int64{const taken=r;return %s+taken.tag+x;}
function TypedOwnerArguments%s(seed:int64):[5]int64{
 Reset();let p=box(%s);let r:ArgRecord%s={owner:box(%s),tag:seed%%1000};
 const a=ReadBox%s(p,Step(1,3));const b=ReadRecord%s(r,Step(2,5));const c=DropBox%s(p,Step(3,7));const d=DropRecord%s(r,Step(4,11));return [a,b,c,d,Count()];
}`, f.name, f.name, f.name, f.name, asInt("boxRead(p)"), f.name, f.name, asInt("boxRead(taken)"), f.name, f.name, asInt("boxRead(r.owner)"), f.name, f.name, asInt("boxRead(taken.owner)"), f.name, left, f.name, right, f.name, f.name, f.name, f.name)
	}
	return map[string]string{"main.kirsrc": source.String(), "owners.kirsrc": ownerArgumentHelpers}
}
