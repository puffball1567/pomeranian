package cppfrontendtest

import "strings"

const boundedSnapshotHelpers = `
import cpp {Step} from "argument_trace";
type Checked={ok:boolean,value:int64};
type Packet={owner:Box<int64>,other:Box<int64>,tag:int64};
export function Fresh(n:int64):Packet{return {owner:box(n),other:box(n+1),tag:n+2};}
export function Make(tag:int64,n:int64):BoundedBox<int64>{return tryBox(Step(tag,n));}
export function Borrow(p:Box<int64>,n:int64):int64{return boxRead(p)+n;}
export function Mutate(p:Box<int64>,n:int64):int64{boxWrite(p,boxRead(p)+n);return boxRead(p);}
export function Drop(p:Box<int64>,n:int64):int64{const q=p;return boxRead(q)+n;}
export function Pair(p:Box<int64>,a:Checked,b:Checked):int64{return boxRead(p)+(a.ok?a.value:-101)+(b.ok?b.value:-103);}
export function Flag(p:Box<int64>,present:boolean):int64{return boxRead(p)+(present?17:-19);}
export function TakePacket(r:Packet,n:int64):int64{const q=r;return boxRead(q.owner)+boxRead(q.other)+q.tag+n;}
export function During(p:Box<int64>,value:Checked):int64{const inner=boxReadChecked(tryBox(77));return boxRead(p)+(value.ok?value.value:0)+(inner.ok?1000:0);}
`

const boundedSnapshotMain = `
import cpp {Reset,Step,Count,At} from "argument_trace";
import cpp {Create,Read} from "counter";
import {Fresh,Make,Borrow,Mutate,Drop,Pair,Flag,TakePacket,During} from "./snapshots.kirsrc";
type Counter=CppObject<"native_counter.hpp","native_fixture::Counter">;
function NativeBorrow(c:Counter,n:int64):int64{return Read(c)+n;}
function NativeDrop(c:Counter,n:int64):int64{const q=c;return Read(q)+n;}
function EvaluateSnapshots(seed:int64):string{
 Reset();const n=seed%1000;const even=n%2==0;let p=box(n);let r=Fresh(n+10);let native=Create(n+20);
 const a=Borrow(p,boxReadChecked(tryBox(n+1)).value);
 const b=Mutate(p,boxReadChecked(Make(1,5)).value);
 const c=Pair(p,boxReadChecked(Make(2,n+2)),boxReadChecked(Make(3,n+3)));
 const d=Flag(p,boxHas(Make(4,n+4)));
 const e=Borrow(r.owner,boxReadChecked(even?Make(5,n+5):Make(6,n+6)).value);
 const f=Mutate(r.owner,boxReadChecked(tryBox(n+7)).value);
 const g=TakePacket(r,boxReadChecked(Make(7,n+8)).value);
 const h=NativeBorrow(native,boxReadChecked(Make(8,n+9)).value);
 const callback=(v:int64):int64=>{let local=box(v);return Borrow(local,boxReadChecked(Make(9,3)).value);};const callbackValue=callback(n);
 const lazy=even?Borrow(p,boxReadChecked(Make(10,n+10)).value):Borrow(p,boxReadChecked(Make(11,n+11)).value);
 const andValue=even&&Flag(p,boxHas(Make(12,1)))>0;
 const orValue=even||Flag(p,boxHas(Make(13,2)))>0;
 let selected=0;let after=0;
 {let x=tryBox(n+30);let y=tryBox(n+40);selected=Borrow(p,boxReadChecked(even?x:y).value);after=Borrow(p,boxReadChecked(Make(14,n+50)).value);}
 const during=During(p,boxReadChecked(Make(15,n+15)));
 const nativeValue=NativeDrop(native,boxReadChecked(Make(16,n+16)).value);
 const dropped=Drop(p,boxReadChecked(Make(17,n+17)).value);
 let trace="";for(let i=0;i<Count();i++){trace+=formatInteger(At(i))+",";}
 const values:[18]int64=[a,b,c,d,e,f,g,h,callbackValue,lazy,andValue?1:0,orValue?1:0,selected,after,during,nativeValue,dropped,Count()];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+trace+"|snapshots\0";
}function result():int64{return 0;}`

func boundedSnapshotFiles() map[string]string {
	var source strings.Builder
	source.WriteString(boundedSnapshotMain)
	for _, f := range collectionFixtures()[:9] {
		left, right := f.name+"(seed)", f.name+"(~seed)"
		asInt := func(v string) string { return "int64(" + v + ")" }
		if f.name == "boolean" {
			left, right = "seed>=0", "seed<0"
			asInt = func(v string) string { return "(" + v + "?1:0)" }
		}
		template := `
function BRead__T__(p:BoundedBox<__T__>,n:int64):int64{return __READ__+n;}
function BDrop__T__(p:BoundedBox<__T__>,n:int64):int64{const q=p;return __TAKEN__+n;}
function TypedSnapshots__T__(seed:int64):[6]int64{
 const n=seed%1000;const left=__LEFT__;const right=__RIGHT__;let p=box(n);
 const a=Borrow(p,__FIRST__);const b=Flag(p,boxHas(tryBox(right)));
 const c=Borrow(p,__SELECTED__);
 let owner=tryBox(left);const d=BRead__T__(owner,__SECOND__);const e=BDrop__T__(owner,__SECOND__);
 const f=Borrow(p,__SECOND__);return [a,b,c,d,e,f];
}`
		source.WriteString(strings.NewReplacer("__T__", f.name, "__READ__", asInt("boxReadChecked(p).value"), "__TAKEN__", asInt("boxReadChecked(q).value"), "__LEFT__", left, "__RIGHT__", right, "__FIRST__", asInt("boxReadChecked(tryBox(left)).value"), "__SELECTED__", asInt("boxReadChecked(n%2==0?tryBox(left):tryBox(right)).value"), "__SECOND__", asInt("boxReadChecked(tryBox(right)).value")).Replace(template))
	}
	return map[string]string{"main.kirsrc": source.String(), "snapshots.kirsrc": boundedSnapshotHelpers}
}
