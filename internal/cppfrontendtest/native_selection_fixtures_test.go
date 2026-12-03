package cppfrontendtest

const nativeSelectionHelpers = `
import cpp {Create,Read,Add} from "counter";import cpp {Step} from "argument_trace";
type Counter=CppObject<"native_counter.hpp","native_fixture::Counter">;type Checked={ok:boolean,value:int64};
export function Make(tag:int64,n:int64):Counter{Step(tag,0);return Create(n);}
export function Pass(c:Counter):Counter{return c;}
export function Choose(flag:boolean,a:Counter,b:Counter):Counter{return flag?a:b;}
export function Generic<T>(flag:boolean,a:Counter,b:Counter,tag:int64,hint:T):Counter{Step(tag,0);return flag?a:b;}
export function Copy(c:Counter,tag:int64,n:int64):Counter{Step(tag,0);return Create(Read(c)+n);}
export function Changed(c:Counter,tag:int64,n:int64):Counter{Step(tag,0);Add(c,n);return c;}
export function Guard(c:Counter,tag:int64):boolean{Step(tag,0);return Read(c)>=0;}
export function FromNative(c:Counter,tag:int64):BoundedBox<int64>{Step(tag,0);return tryBox(Read(c));}
export function Mix(c:Counter,value:int64):int64{return Read(c)+value;}
export function During(c:Counter,value:Checked):int64{const inner=boxReadChecked(tryBox(0));return Read(c)+value.value+(inner.ok?1000:0);}
`

const nativeSelectionMain = `
import cpp {Read,Add} from "counter";import cpp {Live,Created,Released} from "native_stats";import cpp {Reset,Count,At} from "argument_trace";
import {Make,Pass,Choose,Generic,Copy,Changed,Guard,FromNative,Mix,During} from "./select.kirsrc";
type Counter=CppObject<"native_counter.hpp","native_fixture::Counter">;type Hint={seed:int64,label:string};
function EvaluateNativeSelection(seed:int64):string{
 Reset();const before=Created();const freed=Released();const n=seed%1000;const flag=n%2==0;
 let a=Make(1,n);let b=Make(2,n+1);let picked=flag?a:b;const first=Read(picked);const stillTwo=Live();Add(picked,3);const modified=Read(picked);
 a=Make(3,n+2);b=Make(4,n+3);const resetLive=Live();const resetFreed=Released()-freed;
 const returned=Choose(n<0,a,b);const second=Read(returned);const returnedLive=Live();const returnedFreed=Released()-freed;
 const same=flag?picked:picked;const third=Read(same);
 const nested=n%3==0?(flag?Make(5,n+4):Make(6,n+5)):Make(7,n+6);
 const varOrNew=flag?Pass(returned):Make(8,n+7);
 const left=Make(9,n+8);const right=Make(10,n+9);const hint:Hint={seed:n,label:"select\0"+formatInteger(n)};
 const generic=flag?Generic<Hint>(flag,left,right,26,hint):Generic<Hint>(flag,left,right,27,hint);
 const genericLive=Live();const genericFreed=Released()-freed;
 let replacement=Make(11,n+10);const beforeReplace=Released();replacement=flag?Make(12,n+11):Copy(same,13,12);const replaced=Released()-beforeReplace;
 const mutInput=Make(14,n+13);const changed=flag?Changed(mutInput,15,2):Copy(same,16,4);
 const callback=(v:int64):int64=>{let x=Make(17,v);let y=Make(18,v+1);const z=v<0?x:y;return Read(z);};const callbackValue=callback(-n);
 const guardObject=Make(19,n+14);const guarded=Guard(guardObject,20)?(flag?Make(21,n+15):Copy(same,22,5)):Make(23,n+16);
 const checked=Mix(same,boxReadChecked(FromNative(generic,24)).value);const during=During(same,boxReadChecked(FromNative(generic,25)));
 let trace="";for(let i=0;i<Count();i++){trace+=formatInteger(At(i))+",";}
 const values:Array<int64>=[first,modified,stillTwo,resetLive,resetFreed,second,returnedLive,returnedFreed,third,Read(nested),Read(varOrNew),Read(generic),genericLive,genericFreed,replaced,Read(replacement),Read(changed),callbackValue,Read(guarded),checked,during,Created()-before,Released()-freed,Live(),Count()];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+hint.label+"|"+trace+"|native\0";
}function result():int64{return 0;}`

func nativeSelectionFiles() map[string]string {
	return map[string]string{"main.kirsrc": nativeSelectionMain, "select.kirsrc": nativeSelectionHelpers}
}
