package cppfrontendtest

import "strings"

const ownerFactoryHelpers = `
import cpp {Step} from "argument_trace";
type Packet={owner:Box<int64>,other:Box<int64>,tag:int64};type Checked={ok:boolean,value:int64};
export function Fresh(n:int64):Packet{return {owner:box(n),other:box(n+1),tag:n+2};}
export function Observe(p:Box<int64>,n:int64):int64{return boxRead(p)+n;}
export function Flag(p:Box<int64>,present:boolean):int64{return boxRead(p)+(present?17:-19);}
export function Drop(p:Box<int64>,n:int64):int64{const q=p;return boxRead(q)+n;}
export function GObserve<T>(p:Box<int64>,value:T):T{boxRead(p);return value;}
export function FromBox(p:Box<int64>,tag:int64,n:int64):BoundedBox<int64>{Step(tag,0);return tryBox(boxRead(p)+n);}
export function MutateBox(p:Box<int64>,tag:int64,n:int64):BoundedBox<int64>{Step(tag,0);boxWrite(p,boxRead(p)+n);return tryBox(boxRead(p));}
export function TakeBox(p:Box<int64>,tag:int64,n:int64):BoundedBox<int64>{const q=p;Step(tag,0);return tryBox(boxRead(q)+n);}
export function FromRecord(r:Packet,tag:int64,n:int64):BoundedBox<int64>{Step(tag,0);return tryBox(boxRead(r.owner)+boxRead(r.other)+r.tag+n);}
export function TakeRecord(r:Packet,tag:int64,n:int64):BoundedBox<int64>{const q=r;Step(tag,0);return tryBox(boxRead(q.owner)+boxRead(q.other)+q.tag+n);}
export function Clone(p:BoundedBox<int64>,tag:int64):BoundedBox<int64>{Step(tag,0);return tryBox(boxReadChecked(p).value+1);}
export function Pass<T>(p:BoundedBox<int64>,tag:int64,hint:T):BoundedBox<int64>{Step(tag,0);return p;}
export function Make<T>(tag:int64,hint:T,n:int64):BoundedBox<int64>{Step(tag,0);return tryBox(n);}
export function Replace(p:BoundedBox<int64>,tag:int64,n:int64):BoundedBox<int64>{const q=p;boxReadChecked(q);Step(tag,0);return tryBox(n);}
export function Touch<T>(p:Box<int64>,tag:int64,n:int64,hint:T):BoundedBox<int64>{Step(tag,0);boxWrite(p,boxRead(p)+n);return tryBox(boxRead(p));}
export function During(p:Box<int64>,value:Checked):int64{const inner=boxReadChecked(tryBox(77));return boxRead(p)+(value.ok?value.value:0)+(inner.ok?1000:0);}
`

const ownerFactoryMain = `
import cpp {Reset,Step,Count,At} from "argument_trace";import cpp {Create,Read} from "counter";
import {Fresh,Observe,Flag,Drop,GObserve,FromBox,MutateBox,TakeBox,FromRecord,TakeRecord,Clone,Pass,Make,Replace,Touch,During} from "./factories.kirsrc";
type Counter=CppObject<"native_counter.hpp","native_fixture::Counter">;type Hint={code:int64,label:string};type Checked={ok:boolean,value:int64};
function NativeObserve(c:Counter,n:int64):int64{return Read(c)+n;}
function EvaluateOwnerFactories(seed:int64):string{
 Reset();const n=seed%1000;const even=n%2==0;let target=box(n);let source=box(n+10);let record=Fresh(n+20);
 const a=Observe(target,boxReadChecked(FromBox(source,1,1)).value);const b=Observe(target,boxReadChecked(MutateBox(source,2,2)).value);
 const c=Observe(target,boxReadChecked(FromBox(record.owner,3,3)).value);const d=Observe(target,boxReadChecked(MutateBox(record.owner,4,4)).value);
 const e=Observe(target,boxReadChecked(FromRecord(record,5,5)).value);const f=Observe(target,boxReadChecked(TakeRecord(record,6,6)).value);
 const g=Observe(target,boxReadChecked(TakeBox(source,7,7)).value);const h=Observe(target,boxReadChecked(FromBox(target,8,8)).value);
 const hint:Hint={code:n,label:"hint\0"+formatInteger(n)};const generic=GObserve<Checked>(target,boxReadChecked(Make<Hint>(9,hint,n+9)));
 let borrowed=0;let passed=0;let afterPass=0;
 {let token=tryBox(n+30);borrowed=Observe(target,boxReadChecked(Clone(token,10)).value);passed=Observe(target,boxReadChecked(Pass<string>(token,11,"tag")).value);afterPass=Observe(target,boxReadChecked(Make<int64>(12,n,n+32)).value);}
 let replaced=0;let afterReplace=0;
 {let token=tryBox(n+40);replaced=Observe(target,boxReadChecked(Replace(token,13,n+41)).value);afterReplace=Observe(target,boxReadChecked(Make<int64>(14,n,n+42)).value);}
 const token=tryBox(n+50);const during=During(target,boxReadChecked(Pass<int64>(token,15,n)));
 let selected=0;let next=0;
 {let choice=tryBox(n+60);selected=Observe(target,boxReadChecked(even?Pass<int64>(choice,16,n):Make<int64>(17,n,n+61)).value);next=Observe(target,boxReadChecked(Make<int64>(18,n,n+62)).value);}
 const callback=(v:int64):int64=>{let local=box(v);return Observe(local,boxReadChecked(FromBox(local,19,19)).value);};const callbackValue=callback(n);
 let genericBox=box(n+70);const touched=Observe(target,boxReadChecked(Touch<string>(genericBox,20,3,"value")).value);const current=boxRead(genericBox);
 const readonly=box(n+80);const observed=Observe(target,boxReadChecked(FromBox(readonly,21,4)).value);const has=Flag(target,boxHas(FromBox(readonly,23,0)));
 const native=Create(n+100);const nativeValue=NativeObserve(native,boxReadChecked(FromBox(readonly,24,5)).value);
 const dropped=Drop(target,boxReadChecked(Make<int64>(22,n,n+90)).value);const last=boxReadChecked(tryBox(42));
 let trace="";for(let i=0;i<Count();i++){trace+=formatInteger(At(i))+",";}
 const values:Array<int64>=[a,b,c,d,e,f,g,h,generic.ok?1:0,generic.value,borrowed,passed,afterPass,replaced,afterReplace,during,selected,next,callbackValue,touched,current,observed,has,nativeValue,dropped,last.ok?1:0,last.value,Count()];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+hint.label+"|"+trace+"|factories\0";
}function result():int64{return 0;}`

func ownerFactoryFiles() map[string]string {
	var s strings.Builder
	s.WriteString(ownerFactoryMain)
	for _, f := range collectionFixtures()[:9] {
		left, right := f.name+"(seed)", f.name+"(~seed)"
		asInt := func(v string) string { return "int64(" + v + ")" }
		if f.name == "boolean" {
			left, right = "seed>=0", "seed<0"
			asInt = func(v string) string { return "(" + v + "?1:0)" }
		}
		template := `
type FactoryRecord__T__={owner:Box<__T__>,tag:int64};
function ReadFactory__T__(p:Box<__T__>,tag:int64):BoundedBox<__T__>{Step(tag,0);return tryBox(boxRead(p));}
function MutFactory__T__(p:Box<__T__>,next:__T__,tag:int64):BoundedBox<__T__>{Step(tag,0);boxWrite(p,next);return tryBox(boxRead(p));}
function TakeFactory__T__(p:Box<__T__>,tag:int64):BoundedBox<__T__>{const q=p;Step(tag,0);return tryBox(boxRead(q));}
function PassFactory__T__<U>(p:BoundedBox<__T__>,tag:int64,hint:U):BoundedBox<__T__>{Step(tag,0);return p;}
function MakeFactory__T__<U>(tag:int64,hint:U,value:__T__):BoundedBox<__T__>{Step(tag,0);return tryBox(value);}
function TypedOwnerFactories__T__(seed:int64):[8]int64{
 Reset();const n=seed%1000;const left=__LEFT__;const right=__RIGHT__;let target=box(n);let r:FactoryRecord__T__={owner:box(left),tag:n};
 const a=Observe(target,__FIRST__);const has=Flag(target,boxHas(ReadFactory__T__(r.owner,2)));
 let token=tryBox(right);const b=Observe(target,__PASSED__);const c=Observe(target,__MADE__);
 const d=Observe(target,__MUTATED__);let value=box(right);const e=Observe(target,__TAKEN__);
 return [a,has,b,c,d,e,__CURRENT__,Count()];
}`
		s.WriteString(strings.NewReplacer(
			"__T__", f.name,
			"__LEFT__", left,
			"__RIGHT__", right,
			"__FIRST__", asInt("boxReadChecked(ReadFactory"+f.name+"(r.owner,1)).value"),
			"__PASSED__", asInt("boxReadChecked(PassFactory"+f.name+"<int64>(token,3,n)).value"),
			"__MADE__", asInt("boxReadChecked(MakeFactory"+f.name+"<string>(4,\"hint\",right)).value"),
			"__MUTATED__", asInt("boxReadChecked(MutFactory"+f.name+"(r.owner,right,5)).value"),
			"__TAKEN__", asInt("boxReadChecked(TakeFactory"+f.name+"(value,6)).value"),
			"__CURRENT__", asInt("boxRead(r.owner)"),
		).Replace(template))
	}
	return map[string]string{"main.kirsrc": s.String(), "factories.kirsrc": ownerFactoryHelpers}
}
