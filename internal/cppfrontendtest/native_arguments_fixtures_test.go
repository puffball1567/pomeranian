package cppfrontendtest

const nativeArgumentHelpers = `
import cpp {Create,Read,Add} from "counter";import cpp {Live} from "native_stats";import cpp {Step} from "argument_trace";
type Counter=CppObject<"native_counter.hpp","native_fixture::Counter">;type Checked={ok:boolean,value:int64};
export function Make(tag:int64,n:int64):Counter{Step(tag,0);return Create(n);}
export function Pass(c:Counter):Counter{return c;}
export function Phase(tag:int64,n:int64):int64{Step(tag,0);return n+Live()*1000;}
export function ReadArg(c:Counter,tag:int64,n:int64):int64{Step(tag,0);return Read(c)+n+Live()*10000;}
export function MutArg(c:Counter,tag:int64,n:int64):int64{Step(tag,0);Add(c,n);return Read(c)+Live()*10000;}
export function TakeArg(c:Counter,tag:int64,n:int64):int64{const moved=c;Step(tag,0);return Read(moved)+n+Live()*10000;}
export function Pair(a:Counter,b:Counter,tag:int64,n:int64):int64{Step(tag,0);return Read(a)+Read(b)+n+Live()*10000;}
export function Generic<T>(c:Counter,tag:int64,value:T):T{Step(tag,0);Read(c);return value;}
export function Pool(c:Counter,tag:int64):BoundedBox<int64>{Step(tag,0);return tryBox(Read(c));}
export function MakeBox(c:Counter,tag:int64):Box<int64>{Step(tag,0);return box(Read(c));}
export function During(c:Counter,value:Checked):int64{const inner=boxReadChecked(tryBox(0));return Read(c)+value.value+(inner.ok?1000:0)+Live()*10000;}
`

const nativeArgumentMain = `
import cpp {Read,Add} from "counter";import cpp {Live,Created,Released} from "native_stats";import cpp {Reset,Count,At} from "argument_trace";
import {Make,Pass,Phase,ReadArg,MutArg,TakeArg,Pair,Generic,Pool,MakeBox,During} from "./arguments.kirsrc";
type Counter=CppObject<"native_counter.hpp","native_fixture::Counter">;type Hint={code:int64,label:string};
function EvaluateNativeArguments(seed:int64):string{
 Reset();const before=Created();const freed=Released();const n=seed%1000;const flag=n%2==0;
 const a=ReadArg(Make(1,n),2,Phase(3,1));const b=MutArg(Make(4,n+2),5,Phase(6,3));const c=TakeArg(Make(7,n+4),8,Phase(9,5));
 const pair=Pair(Make(10,n+6),Make(11,n+7),12,Phase(13,7));const nested=ReadArg(Pass(Make(14,n+8)),15,Phase(16,9));
 let readSelected=0;let mutSelected=0;let takeSelected=0;
 {let left=Make(17,n+10);let right=Make(18,n+11);readSelected=ReadArg(flag?left:right,19,Phase(20,11));
 left=Make(21,n+12);right=Make(22,n+13);mutSelected=MutArg(flag?left:right,23,Phase(24,13));
 left=Make(25,n+14);right=Make(26,n+15);takeSelected=TakeArg(flag?left:right,27,Phase(28,15));}
 const afterBlock=Live();Add(Make(29,n+16),Phase(30,17));const raw=Read(flag?Make(31,n+18):Make(32,n+19));
 const guarded=Read(Make(33,n))>=0?ReadArg(Make(34,n+20),35,Phase(36,19)):TakeArg(Make(37,n+21),38,Phase(39,21));
 const callback=(v:int64):int64=>ReadArg(Make(40,v),41,Phase(42,23));const callbackValue=callback(-n);
 const generic=Generic<Hint>(Make(43,n+22),44,{code:Phase(45,25),label:"temp\0"+formatInteger(n)});
 const slot=boxReadChecked(Pool(Pass(Make(46,n+24)),47));const during=During(Make(48,n+26),boxReadChecked(Pool(Make(49,n+27),50)));
 for(let i=0;i<3;i++){Add(Make(54,n+i),Phase(55,1));}
 const boxed=boxRead(MakeBox(Make(56,n+30),57));
 let trace="";for(let i=0;i<Count();i++){trace+=formatInteger(At(i))+",";}
 const values:Array<int64>=[a,b,c,pair,nested,readSelected,mutSelected,takeSelected,afterBlock,raw,guarded,callbackValue,generic.code,slot.ok?1:0,slot.value,during,boxed,Created()-before,Released()-freed,Live(),Count()];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+generic.label+"|"+trace+"|arguments\0";
}function result():int64{return 0;}`

func nativeArgumentFiles() map[string]string {
	return map[string]string{"main.kirsrc": nativeArgumentMain, "arguments.kirsrc": nativeArgumentHelpers}
}
