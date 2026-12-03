package cppfrontendtest

import "strings"

const floatingConcurrencyWorker = `
type Job$W=Task<$F>;type Pipe$W=Channel<$F>;
function Identity$W(value:$F):$F{return value;}
function Encode$W(bits:$B):$F{return bitCast<$F>(bits);}
function Decode$W(value:$F):$B{return bitCast<$B>(value);}
function Inner$W(n:int64):$F{const x=$F(n%31)/$F(4);return x*$F(1.5)+$F(0.25);}
function Numeric$W(n:int64):$F{return Inner$W(n);}
function Neighbor$W(value:$F):$F{return copySign(nextUp(value),value);}
function Classify$W(value:$F):uint64{return (isFinite(value)?1:0)+(isNaN(value)?2:0)+(isInfinite(value)?4:0)+(signBit(value)?8:0);}
function Copy$W(job:Job$W):Job$W{return job;}
function Rebind$W(job:Job$W,value:$F):Job$W{job=startTask(Identity$W,value);return job;}
function Receive$W(pipe:Pipe$W):$F{const r=channelReceive(pipe);return r.value;}
function Alias$W(pipe:Pipe$W):Pipe$W{return pipe;}
export function Run$W(aBits:$B,bBits:$B,n:int64,flag:boolean):[30]uint64{
 const a=bitCast<$F>(aBits);const b=bitCast<$F>(bBits);let input=a;
 let job=startTask(Identity$W,input);const alias=Copy$W(job);input=b;
 const first=taskJoin(job);job=null;const repeat=taskJoin(alias);
 const replacement=Rebind$W(alias,b);const isolated=taskJoin(alias);const replaced=taskJoin(replacement);
 const selected=taskJoin(flag?alias:replacement);
 const encoded=taskJoin(startTask(Encode$W,aBits));const decoded=taskJoin(startTask(Decode$W,a));
 const numeric=taskJoin(startTask(Numeric$W,n));
 const finite=$F(n%31)/$F(4);const neighbor=taskJoin(startTask(Neighbor$W,finite));
 const classified=taskJoin(startTask(Classify$W,a));
 const empty:Job$W=null;const absent=taskJoin(empty);
 const presence=(taskHas(alias)?1:0)+(taskHas(replacement)?2:0)+(!taskHas(empty)?4:0)+(!taskHas(job)?8:0)+(bitCast<$B>(input)==bBits?16:0);
 let pipe=new Channel<$F>(1+(n%3+3)%3);const retained=Alias$W(pipe);
 const receiver=startTask(Receive$W,pipe);
 if(!channelHas(pipe)||!taskHas(receiver)){channelClose(pipe);return [0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0];}
 const sent=channelSend(pipe,a);const sentAgain=channelSend(retained,b);pipe=null;
 const closed=channelClose(retained);const duplicate=channelClose(retained);const failed=channelSend(retained,a);
 const received=taskJoin(receiver);const receivedAgain=taskJoin(receiver);const remaining=channelReceive(retained);const drained=channelReceive(retained);
 const none:Pipe$W=null;const nilRead=channelReceive(none);
 const nilFlags=(!channelHas(pipe)?1:0)+(channelHas(retained)?2:0)+(!channelHas(none)?4:0)+(!channelClose(none)?8:0)+(!channelSend(none,a)?16:0)+(!nilRead.ok?32:0);
 const afterClose=taskJoin(startTask(Receive$W,retained));
 const zero=new Channel<$F>(0);const negative=new Channel<$F>(-1);const excess=new Channel<$F>(65537);
 const capacities=(!channelHas(zero)?1:0)+(!channelHas(negative)?2:0)+(!channelHas(excess)?4:0);
 return [uint64(bitCast<$B>(first.value)),uint64(bitCast<$B>(repeat.value)),uint64(bitCast<$B>(isolated.value)),uint64(bitCast<$B>(replaced.value)),uint64(bitCast<$B>(selected.value)),
 uint64(bitCast<$B>(encoded.value)),uint64(decoded.value),uint64(bitCast<$B>(numeric.value)),uint64(bitCast<$B>(neighbor.value)),classified.value,
 absent.ok?1:0,uint64(bitCast<$B>(absent.value)),uint64(presence),sent?1:0,sentAgain?1:0,closed?1:0,duplicate?1:0,failed?1:0,
 received.ok?1:0,uint64(bitCast<$B>(received.value)),uint64(bitCast<$B>(receivedAgain.value)),remaining.ok?1:0,uint64(bitCast<$B>(remaining.value)),
 drained.ok?1:0,uint64(bitCast<$B>(drained.value)),uint64(bitCast<$B>(nilRead.value)),uint64(nilFlags),afterClose.ok?1:0,uint64(bitCast<$B>(afterClose.value)),uint64(capacities)];
}`
const floatingConcurrencyMain = `import {Run64} from "./workers64.kirsrc";import {Run32} from "./workers32.kirsrc";
function Wide(a:uint64,b:uint64,n:int64,flag:boolean):[30]uint64{return Run64(a,b,n,flag);}
function Narrow(a:uint32,b:uint32,n:int64,flag:boolean):[30]uint64{return Run32(a,b,n,flag);}
function result():int64{return 0;}`

func floatingConcurrencyFiles() map[string]string {
	return map[string]string{"main.kirsrc": floatingConcurrencyMain,
		"workers64.kirsrc": strings.NewReplacer("$W", "64", "$F", "float64", "$B", "uint64").Replace(floatingConcurrencyWorker),
		"workers32.kirsrc": strings.NewReplacer("$W", "32", "$F", "float32", "$B", "uint32").Replace(floatingConcurrencyWorker)}
}
