package cppfrontendtest

const ownerTemporaryHelpers = `
import cpp {Step} from "argument_trace";import cpp {Create,Read} from "counter";import cpp {Live} from "native_stats";
type R={owner:Box<int64>,tag:int64};type Counter=CppObject<"native_counter.hpp","native_fixture::Counter">;
export function MakeBox(tag:int64,n:int64):Box<int64>{Step(tag,0);return box(n);}
export function PassBox(p:Box<int64>):Box<int64>{return p;}
export function Borrow(p:Box<int64>,tag:int64,n:int64):int64{Step(tag,0);return boxRead(p)+n;}
export function Mutate(p:Box<int64>,tag:int64,n:int64):int64{Step(tag,0);boxWrite(p,boxRead(p)+n);return boxRead(p);}
export function Take(p:Box<int64>,tag:int64,n:int64):int64{const q=p;Step(tag,0);return boxRead(q)+n;}
export function Fresh(tag:int64,n:int64):R{Step(tag,0);return {owner:box(n),tag:n+1};}
export function PassRecord(r:R):R{return r;}
export function BorrowRecord(r:R,tag:int64,n:int64):int64{Step(tag,0);return boxRead(r.owner)+r.tag+n;}
export function MutateRecord(r:R,tag:int64,n:int64):int64{Step(tag,0);r.owner=box(boxRead(r.owner)+n);r.tag+=2;return boxRead(r.owner)+r.tag;}
export function TakeRecord(r:R,tag:int64,n:int64):int64{const q=r;Step(tag,0);return boxRead(q.owner)+q.tag+n;}
export function Pool(tag:int64,n:int64):BoundedBox<int64>{Step(tag,0);return tryBox(n);}
export function PassPool(p:BoundedBox<int64>):BoundedBox<int64>{return p;}
export function Probe(tag:int64,n:int64):int64{Step(tag,0);const p=boxReadChecked(tryBox(n));return p.value+(p.ok?100:0);}
export function BorrowPool(p:BoundedBox<int64>,tag:int64,n:int64):int64{Step(tag,0);const v=boxReadChecked(p);const another=boxReadChecked(tryBox(0));return v.value+n+(v.ok?100:0)+(another.ok?1000:0);}
export function MutatePool(p:BoundedBox<int64>,tag:int64,n:int64):int64{Step(tag,0);const old=boxReadChecked(p);const changed=boxWriteChecked(p,old.value+n);return boxReadChecked(p).value+(changed?100:0);}
export function TakePool(p:BoundedBox<int64>,tag:int64,n:int64):int64{const q=p;return BorrowPool(q,tag,n);}
export function PoolPair(a:BoundedBox<int64>,b:BoundedBox<int64>,n:int64):int64{return boxReadChecked(a).value+boxReadChecked(b).value+n;}
export function FromBox(p:Box<int64>):Counter{return Create(boxRead(p));}
export function FromRecord(r:R):BoundedBox<int64>{return tryBox(boxRead(r.owner)+r.tag);}
export function Mixed(c:Counter,p:Box<int64>,b:BoundedBox<int64>,r:R,n:int64):int64{return Read(c)+boxRead(p)+boxReadChecked(b).value+boxRead(r.owner)+r.tag+n+Live()*10000;}
export function Hint<T>(p:Box<int64>,value:T,n:int64):T{Step(n,0);boxRead(p);return value;}
`
const ownerTemporaryMain = `
import cpp {Reset,Step,Count,At} from "argument_trace";import cpp {Read,Add,Create} from "counter";
import {MakeBox,PassBox,Borrow,Mutate,Take,Fresh,PassRecord,BorrowRecord,MutateRecord,TakeRecord,Pool,PassPool,Probe,BorrowPool,MutatePool,TakePool,PoolPair,FromBox,FromRecord,Mixed,Hint} from "./owners.kirsrc";
function EvaluateOwnerTemporaries(seed:int64):string{
 Reset();const n=seed%1000;const flag=n%2==0;
 const a=Borrow(box(n),1,Step(2,3));const b=Mutate(MakeBox(3,n+1),4,Step(5,5));const c=Take(PassBox(MakeBox(6,n+2)),7,Step(8,7));
 const d=BorrowRecord({owner:box(n+3),tag:4},9,Step(10,11));const e=MutateRecord(Fresh(11,n+4),12,Step(13,13));const f=TakeRecord({...PassRecord(Fresh(14,n+5)),tag:n+6},15,Step(16,17));
 let selectedBox=0;let selectedRecord=0;let selectedPool=0;
 {const left=box(n+6);const right=box(n+7);selectedBox=Mutate(flag?left:right,17,Step(18,19));}
 {const left=Fresh(19,n+8);const right=Fresh(20,n+9);selectedRecord=MutateRecord(flag?left:right,21,Step(22,23));}
 {const left=Pool(23,n+10);const right=Pool(24,n+11);selectedPool=MutatePool(flag?left:right,25,Step(26,29));}
 const g=BorrowPool(Pool(27,n+12),28,Probe(29,31));const h=MutatePool(tryBox(n+13),30,Probe(31,37));const i=TakePool(PassPool(Pool(32,n+14)),33,Probe(34,41));
 const pair=PoolPair(Pool(35,n+15),Pool(36,n+16),boxReadChecked(Pool(37,n+17)).value+Probe(38,43));
 const snapshot=Borrow(box(n+18),39,boxRead(PassBox(MakeBox(40,n+19)))+boxRead(Fresh(41,n+20).owner)+Step(42,47));
 const afterSnapshot=BorrowPool(tryBox(n+21),43,boxReadChecked(PassPool(Pool(44,n+22))).value+Probe(45,53));
 const mixed=Mixed(FromBox(box(n+23)),MakeBox(46,n+24),Pool(47,n+25),Fresh(48,n+26),boxRead(box(n+27))+Step(49,59));
 const fromRecord=BorrowPool(FromRecord(Fresh(50,n+28)),51,Probe(52,61));
 const callback=(v:int64):int64=>Take(box(v),53,Step(54,67));const cb=callback(-n);
 const hint=Hint<{code:int64,text:string}>(box(n),{code:Step(55,71),text:"hint\0"+formatInteger(n)},56);
 let loop=0;for(let j=0;j<3;j++){loop+=Borrow(box(n+j),57,Step(58,1));}
 const values:Array<int64>=[a,b,c,d,e,f,selectedBox,selectedRecord,selectedPool,g,h,i,pair,snapshot,afterSnapshot,mixed,fromRecord,cb,hint.code,loop,Count()];
 let trace="";for(let j=0;j<Count();j++){trace+=formatInteger(At(j))+",";}
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+hint.text+"|"+trace+"|temporaries\0";
}function result():int64{return 0;}`

func ownerTemporaryFiles() map[string]string {
	return map[string]string{"main.kirsrc": ownerTemporaryMain, "owners.kirsrc": ownerTemporaryHelpers}
}
