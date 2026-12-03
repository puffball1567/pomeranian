package cppfrontendtest

import "strings"

const nativeFactoryHelpers = `
import cpp {Create,Read,Add} from "counter";import cpp {Step} from "argument_trace";
type Counter=CppObject<"native_counter.hpp","native_fixture::Counter">;
type Packet={owner:Box<int64>,other:Box<int64>,tag:int64};type Checked={ok:boolean,value:int64};
export function Observe(c:Counter,n:int64):int64{return Read(c)+n;}
export function Flag(c:Counter,present:boolean):int64{return Read(c)+(present?17:-19);}
export function Drop(c:Counter,n:int64):int64{const moved=c;return Read(moved)+n;}
export function ReadPool(c:Counter,tag:int64,n:int64):BoundedBox<int64>{Step(tag,0);return tryBox(Read(c)+n);}
export function MutPool(c:Counter,tag:int64,n:int64):BoundedBox<int64>{Step(tag,0);Add(c,n);return tryBox(Read(c));}
export function TakePool(c:Counter,tag:int64,n:int64):BoundedBox<int64>{const moved=c;Step(tag,0);return tryBox(Read(moved)+n);}
export function GenericPool<T>(c:Counter,tag:int64,hint:T,n:int64):BoundedBox<int64>{Step(tag,0);return tryBox(Read(c)+n);}
export function GMutPool<T>(c:Counter,tag:int64,hint:T,n:int64):BoundedBox<int64>{Step(tag,0);Add(c,n);return tryBox(Read(c));}
export function ReadBox(c:Counter,tag:int64,n:int64):Box<int64>{Step(tag,0);return box(Read(c)+n);}
export function TakeBox(c:Counter,tag:int64,n:int64):Box<int64>{const moved=c;Step(tag,0);return box(Read(moved)+n);}
export function ReadRecord(c:Counter,tag:int64,n:int64):Packet{Step(tag,0);const value=Read(c)+n;return {owner:box(value),other:box(value+1),tag:n};}
export function TakeRecord(c:Counter,tag:int64,n:int64):Packet{const moved=c;Step(tag,0);const value=Read(moved)+n;return {owner:box(value),other:box(value+1),tag:n};}
export function During(c:Counter,value:Checked):int64{const inner=boxReadChecked(tryBox(99));return Read(c)+value.value+(inner.ok?1000:0);}
`

const nativeFactoryMain = `
import cpp {Create,Read,Add} from "counter";import cpp {Live,Created,Released} from "native_stats";import cpp {Reset,Step,Count,At} from "argument_trace";
import {Observe,Flag,Drop,ReadPool,MutPool,TakePool,GenericPool,GMutPool,ReadBox,TakeBox,ReadRecord,TakeRecord,During} from "./factories.kirsrc";
type Counter=CppObject<"native_counter.hpp","native_fixture::Counter">;type Hint={code:int64,label:string};
function EvaluateNativeFactories(seed:int64):string{
 Reset();const before=Created();const freed=Released();const n=seed%1000;const even=n%2==0;
 let parent=Create(n);let input=Create(n+10);
 const a=Observe(parent,boxReadChecked(ReadPool(input,1,1)).value);
 const b=Observe(parent,boxReadChecked(MutPool(input,2,2)).value);
 const c=Observe(parent,boxReadChecked(ReadPool(parent,3,3)).value);
 let disposable=Create(n+20);const d=Observe(parent,boxReadChecked(TakePool(disposable,4,4)).value);const releasedAfterDrop=Released()-freed;
 const hint:Hint={code:n,label:"native\0"+formatInteger(n)};
 const e=Observe(parent,boxReadChecked(GenericPool<Hint>(input,5,hint,5)).value);
 const selected=Observe(parent,boxReadChecked(even?ReadPool(input,6,6):MutPool(input,7,7)).value);const current=Read(input);
 const has=Flag(parent,boxHas(ReadPool(input,8,0)));const guarded=even&&boxHas(ReadPool(input,9,0));
 const chosenBox=even?ReadBox(input,10,10):ReadBox(input,11,11);
 let other=Create(n+30);const chosenRecord=even?ReadRecord(input,12,12):TakeRecord(other,13,13);
 let transfer=Create(n+40);const consumedBox=even?TakeBox(transfer,14,14):TakeBox(transfer,15,15);
 const callback=(v:int64):int64=>{let local=Create(v);return Observe(local,boxReadChecked(ReadPool(local,16,16)).value);};const callbackValue=callback(n);
 const genericMutated=Observe(parent,boxReadChecked(GMutPool<string>(input,17,"hint",3)).value);
 const during=During(parent,boxReadChecked(ReadPool(input,18,18)));
 const dropped=Drop(parent,boxReadChecked(ReadPool(input,19,19)).value);const last=boxReadChecked(tryBox(42));
 let trace="";for(let i=0;i<Count();i++){trace+=formatInteger(At(i))+",";}
 const values:Array<int64>=[a,b,c,d,releasedAfterDrop,e,selected,current,has,guarded?1:0,boxRead(chosenBox),boxRead(chosenRecord.owner),boxRead(chosenRecord.other),chosenRecord.tag,boxRead(consumedBox),callbackValue,genericMutated,Read(input),during,dropped,last.ok?1:0,last.value,Created()-before,Released()-freed,Live(),Count()];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+hint.label+"|"+trace+"|factories\0";
}
function NativeScalarRead(c:Counter,tag:int64,n:int64):int64{Step(tag,0);return Read(c)+n;}
function NativeScalarMut(c:Counter,tag:int64,n:int64):int64{Step(tag,0);Add(c,n);return Read(c);}
function NativeScalarTake(c:Counter,tag:int64,n:int64):int64{const moved=c;Step(tag,0);return Read(moved)+n;}
function EvaluateNativeLazy(seed:int64):[10]int64{
 Reset();const freed=Released();const n=seed%1000;const even=n%2==0;let c=Create(n);
 const a=even?NativeScalarMut(c,30,1):NativeScalarRead(c,31,2);const after=Read(c);
 const guarded=even&&NativeScalarMut(c,32,3)>0;const optional=even||NativeScalarMut(c,33,4)>0;const seen=Read(c);
 let consumed=Create(n+10);const selected=even?NativeScalarTake(consumed,34,5):NativeScalarRead(consumed,35,6);
 let logical=Create(n+20);const consumedGuard=even&&NativeScalarTake(logical,36,1)>0;
 return [a,after,guarded?1:0,optional?1:0,seen,selected,consumedGuard?1:0,Released()-freed,Count(),Live()];
}function result():int64{return 0;}`

func nativeFactoryFiles() map[string]string {
	var s strings.Builder
	s.WriteString(nativeFactoryMain)
	for _, f := range collectionFixtures()[:9] {
		left, right := f.name+"(seed)", f.name+"(~seed)"
		asInt := func(v string) string { return "int64(" + v + ")" }
		if f.name == "boolean" {
			left, right = "seed>=0", "seed<0"
			asInt = func(v string) string { return "(" + v + "?1:0)" }
		}
		template := `
function NativeRead__T__(c:Counter,tag:int64,left:__T__,right:__T__):BoundedBox<__T__>{Step(tag,0);return tryBox(Read(c)%2==0?left:right);}
function NativeMut__T__(c:Counter,tag:int64,left:__T__,right:__T__):BoundedBox<__T__>{Step(tag,0);Add(c,1);return tryBox(Read(c)%2==0?left:right);}
function NativeTake__T__(c:Counter,tag:int64,left:__T__,right:__T__):BoundedBox<__T__>{const moved=c;Step(tag,0);return tryBox(Read(moved)%2==0?left:right);}
function TypedNativeFactories__T__(seed:int64):[8]int64{
 Reset();const freed=Released();const n=seed%1000;const left=__LEFT__;const right=__RIGHT__;const target=box(n);let c=Create(n);
 const a=BoxObserve(target,__FIRST__);const has=boxHas(NativeRead__T__(c,2,left,right));
 const b=BoxObserve(target,__MUTATED__);const d=BoxObserve(target,__TAKEN__);const last=boxReadChecked(tryBox(right));
 return [a,has?1:0,b,d,__LAST__,last.ok?1:0,Released()-freed,Count()];
}`
		s.WriteString(strings.NewReplacer("__T__", f.name, "__LEFT__", left, "__RIGHT__", right,
			"__FIRST__", asInt("boxReadChecked(NativeRead"+f.name+"(c,1,left,right)).value"),
			"__MUTATED__", asInt("boxReadChecked(NativeMut"+f.name+"(c,3,left,right)).value"),
			"__TAKEN__", asInt("boxReadChecked(NativeTake"+f.name+"(c,4,left,right)).value"),
			"__LAST__", asInt("last.value")).Replace(template))
	}
	s.WriteString("\nfunction BoxObserve(p:Box<int64>,value:int64):int64{return boxRead(p)+value;}\n")
	return map[string]string{"main.kirsrc": s.String(), "factories.kirsrc": nativeFactoryHelpers}
}
