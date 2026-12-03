package cppfrontendtest

const stringOwnerSource = `
function Drain(p:Box<string>):string{const local=p;return boxRead(local);}
function Read(p:Box<string>):string{return boxRead(p);}
function Write(p:Box<string>,v:string):void{boxWrite(p,v);}
function Observe(a:string,b:string):{flags:uint64;values:[8]string}{
 let p=box(a);const before=Read(p);let observed="";let present=false;
 {const r:Ref<string>=boxRef(p);const got=refRead(r);observed=got.value;present=refHas(r)&&got.ok;}
 Write(p,b);const after=Read(p);const drained=Drain(p);
 const none:Ref<string>=null;const missing=refRead(none);
 const boxed=box(a);let h:{item:Box<string>;tag:int64}={item:boxed,tag:0};
 boxWrite(h.item,b);const field=boxRead(h.item);let fieldSeen="";
 {const r=boxRef(h.item);fieldSeen=refRead(r).value;}
 boxWrite(h.item,a);
 return {flags:(present?uint64(1):uint64(0))|(!refHas(none)&&!missing.ok?uint64(2):uint64(0)),values:[before,observed,after,drained,missing.value,field,fieldSeen,boxRead(h.item)]};
}
function result():int64{return 42;}`
