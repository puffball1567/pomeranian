package cppfrontendtest

import "strings"

const genericOwnerHelpers = `
import cpp {Step} from "argument_trace";
type Packet={owner:Box<int64>,tag:int64};
export function Fresh(n:int64):Packet{return {owner:box(n),tag:n+10};}
export function Value<T>(tag:int64,value:T):T{Step(tag,0);return value;}
export function Read<T>(p:Box<int64>,value:T):T{boxRead(p);return value;}
export function Update<T>(p:Box<int64>,delta:int64,value:T):T{boxWrite(p,boxRead(p)+delta);return value;}
export function Drop<T>(p:Box<int64>,value:T):T{const q=p;boxRead(q);return value;}
export function Keep<T>(p:Box<int64>,value:T):Box<int64>{boxRead(p);return p;}
export function Forward<T>(p:Box<int64>,value:T):T{return Read<T>(p,value);}
export function Default<T=int64>(p:Box<int64>,value:int64):int64{boxRead(p);return value;}
export function Pair<T,U>(p:Box<int64>,first:T,second:U):T{boxRead(p);return first;}
export function TouchPacket<T>(r:Packet,delta:int64,value:T):T{boxWrite(r.owner,boxRead(r.owner)+delta);return value;}
export function TakeRecord<T>(r:Packet,value:T):Packet{boxRead(r.owner);return r;}
export function Replace<T>(p:Box<int64>,items:Array<T>,value:T):Array<T>{boxRead(p);return arrayWrite(items,0,value).value;}
export function ReplaceMap<T extends comparable>(p:Box<int64>,items:Map<string,T>,value:T):Map<string,T>{boxRead(p);return mapSet(items,"key",value);}
`

const genericOwnerMain = `
import cpp {Reset,Step,Count,At,Moves} from "argument_trace";
import cpp {Create,Read as NativeValue,Add} from "counter";
import {Fresh,Value,Read,Update,Drop,Keep,Forward,Default,Pair,TouchPacket,TakeRecord,Replace,ReplaceMap} from "./generic.kirsrc";
type Counter=CppObject<"native_counter.hpp","native_fixture::Counter">;
type Payload={code:int64,values:[2]int64,text:string};type Unary=(value:int64)=>int64;
function Plus(value:int64):int64{return value+1;}
function NativeUpdate<T>(c:Counter,delta:int64,value:T):T{Add(c,delta);return value;}
function NativeDrop<T>(c:Counter,value:T):T{const q=c;NativeValue(q);return value;}
function NativeKeep<T>(c:Counter,value:T):Counter{NativeValue(c);return c;}
function EvaluateGenericOwners(seed:int64):string{
 Reset();const n=seed%1000;let p=box(n);let r=Fresh(n+10);let native=Create(n+30);
 const a=Read<int64>(p,Step(1,n+1));const b=Update<int64>(p,Step(2,5),Step(3,n+2));
 const c=Forward<boolean>(p,Step(4,n)%2==0);const d=Read(p,Step(5,n+3));
 const e=Read<int64>(r.owner,Step(6,n+4));const f=Update<int64>(r.owner,Step(7,2),Step(8,n+5));const g=TouchPacket<int64>(r,Step(9,3),Step(10,n+6));
 const text=Read<string>(p,"generic\0"+formatInteger(Step(11,n+7)));
 const fixed=Read<[2]int64>(p,[Step(12,n+8),Step(13,n+9)]);
 const original:Array<int64>=[n+10,n+11];const changed=Replace<int64>(p,original,Step(14,n+12));
 const defaulted=Default(p,Step(15,n+13));
 const record:Payload={code:n+14,values:[n+15,n+16],text:"record\0"+formatInteger(n)};let recordCopy=Read<Payload>(p,Value<Payload>(16,record));recordCopy.values[0]=n+17;
 const originalMap=mapSet(new Map<string,int64>(),"key",n+18);const changedMap=ReplaceMap<int64>(p,originalMap,Step(17,n+19));
 const callback=Pair<Unary,int64>(p,Plus,Step(18,n+20));const callbackValue=callback(n);
 const fp32=Read<float32>(p,float32(Step(19,n+21)));const fp64=Read<float64>(p,float64(Step(20,n+22)));
 const z64=Read<complex64>(p,complex64(float32(Step(21,n+23)),float32(n+24)));const z128=Read<complex128>(p,complex128(float64(Step(22,n+25)),float64(n+26)));
 const nativeUpdated=NativeUpdate<int64>(native,Step(23,7),Step(24,n+27));const nativeNow=NativeValue(native);const nativeDropped=NativeDrop<int64>(native,Step(25,n+28));
 let direct=Create(n+40);const beforeDirect=Moves();const directResult=NativeKeep<int64>(direct,3);const directMoves=Moves()-beforeDirect;
 let staged=Create(n+40);const beforeStaged=Moves();const stagedResult=NativeKeep<int64>(staged,Step(26,3));const stagedMoves=Moves()-beforeStaged;
 let q=box(n+100);const kept=Keep<string>(q,"keep\0"+formatInteger(Step(27,n+29)));
 const lazy=c?Read<int64>(p,Step(30,n+32)):Read<int64>(p,Step(31,n+33));
 const local=(v:int64):int64=>{let owner=box(v);return Read<int64>(owner,Step(32,v+34));};const localValue=local(n);
 const pValue=boxRead(p);const dropped=Drop<int64>(p,Step(28,n+30));const keptRecord=TakeRecord<int64>(r,Step(29,n+31));
 let trace="";for(let i=0;i<Count();i++){trace+=formatInteger(At(i))+",";}
 const values:Array<int64>=[a,b,c?1:0,d,e,f,g,pValue,boxRead(keptRecord.owner),keptRecord.tag,fixed[0],fixed[1],arrayRead(original,0).value,arrayRead(changed,0).value,defaulted,record.values[0],recordCopy.values[0],mapGet(originalMap,"key").value,mapGet(changedMap,"key").value,callbackValue,tryInteger<int64>(fp32).value,tryInteger<int64>(fp64).value,tryInteger<int64>(real(z64)).value,tryInteger<int64>(imag(z64)).value,tryInteger<int64>(real(z128)).value,tryInteger<int64>(imag(z128)).value,nativeNow,nativeUpdated,nativeDropped,NativeValue(directResult),NativeValue(stagedResult),directMoves,stagedMoves,boxRead(kept),dropped,lazy,localValue,Count()];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+text+"|"+recordCopy.text+"|"+trace+"|generic\0";
}function result():int64{return 0;}`

func genericOwnerFiles() map[string]string {
	var source strings.Builder
	source.WriteString(genericOwnerMain)
	for _, f := range collectionFixtures()[:9] {
		left, right := f.name+"(seed)", f.name+"(~seed)"
		asInt := func(v string) string { return "int64(" + v + ")" }
		if f.name == "boolean" {
			left, right = "seed>=0", "seed<0"
			asInt = func(v string) string { return "(" + v + "?1:0)" }
		}
		template := `
function GRead__T__<V>(p:Box<__T__>,value:V):V{boxRead(p);return value;}
function GSet__T__<V>(p:Box<__T__>,next:__T__,value:V):V{boxWrite(p,next);return value;}
function GDrop__T__<V>(p:Box<__T__>,value:V):V{const q=p;boxRead(q);return value;}
function TypedGenericOwners__T__(seed:int64):[5]int64{
 Reset();const left=__LEFT__;const right=__RIGHT__;let p=box(left);
 const a=GRead__T__<__T__>(p,Value<__T__>(1,right));const b=GSet__T__<__T__>(p,right,Value<__T__>(2,left));const observed=boxRead(p);const c=GDrop__T__<__T__>(p,Value<__T__>(3,left));
 return [__A__,__B__,__OBSERVED__,__C__,Count()];
}`
		source.WriteString(strings.NewReplacer("__T__", f.name, "__LEFT__", left, "__RIGHT__", right, "__A__", asInt("a"), "__B__", asInt("b"), "__OBSERVED__", asInt("observed"), "__C__", asInt("c")).Replace(template))
	}
	return map[string]string{"main.kirsrc": source.String(), "generic.kirsrc": genericOwnerHelpers}
}
