package cppfrontendtest

import (
	"fmt"
	"strings"
)

const channelDataTemplate = `
type Packet$N={samples:[3]$T,header:{active:boolean,sequence:uint64}};
type Batch$N={rows:[3]Packet$N,count:uint64,closed:boolean};
function Word$N(v:$T):uint64{return $WORD;}
function Array$N(v:[2]$T):[2]$T{return v;}
function PacketValue$N(v:Packet$N):Packet$N{return v;}
function Read$N(c:Channel<Packet$N>):Batch$N{
 const empty:Packet$N={samples:[$ZERO,$ZERO,$ZERO],header:{active:false,sequence:0}};
 let rows:[3]Packet$N=[empty,empty,empty];let count:uint64=0;
 while(count<3){const r=channelReceive(c);if(!r.ok){break;}rows[count]=r.value;count+=1;}
 const final=channelReceive(c);return {rows,count,closed:!final.ok};
}
export function Run$N(x:uint64,y:uint64):[32]uint64{
 const a=$A;const b=$B;const zero=$ZERO;const out:[32]uint64=[$ZEROS];
 let c=new Channel<Packet$N>(int64(1+x%2));const alias=c;
 if(!channelHas(c)){return out;}
 const job=startTask(Read$N,c);if(!taskHas(job)){channelClose(c);return out;}
 let p:Packet$N={samples:[a,b,zero],header:{active:true,sequence:x}};let sent:uint64=0;
 for(let i:uint64=0;i<3;i++){p.samples[0]=a;p.header.sequence=x+i;if(channelSend(alias,p)){sent+=1;}p.samples[0]=b;p.header.sequence=y;}
 c=null;const closed=channelClose(alias);const duplicate=channelClose(alias);const failed=channelSend(alias,p);
 const result=taskJoin(job);let changed=taskJoin(job);changed.value.rows[0].samples[0]=b;const repeated=taskJoin(job);
 const arrays=new Channel<[2]$T>(2);let input:[2]$T=[a,b];channelSend(arrays,input);input[0]=b;input[1]=a;channelSend(arrays,input);channelClose(arrays);
 const first=channelReceive(arrays);const second=channelReceive(arrays);const drained=channelReceive(arrays);
 const nilRecord:Channel<Packet$N>=null;const absent=channelReceive(nilRecord);
 const nilArray:Channel<[2]$T>=null;const emptyArray=channelReceive(nilArray);
 return [sent,closed?1:0,duplicate?1:0,failed?1:0,result.ok?1:0,result.value.count,result.value.closed?1:0,!channelHas(c)&&channelHas(alias)?1:0,
 result.value.rows[0].header.sequence,Word$N(result.value.rows[0].samples[0]),Word$N(result.value.rows[0].samples[1]),Word$N(result.value.rows[0].samples[2]),
 result.value.rows[1].header.sequence,Word$N(result.value.rows[1].samples[0]),Word$N(result.value.rows[1].samples[1]),Word$N(result.value.rows[1].samples[2]),
 result.value.rows[2].header.sequence,Word$N(result.value.rows[2].samples[0]),Word$N(result.value.rows[2].samples[1]),Word$N(result.value.rows[2].samples[2]),
 Word$N(repeated.value.rows[0].samples[0]),Word$N(changed.value.rows[0].samples[0]),Word$N(first.value[0]),Word$N(first.value[1]),Word$N(second.value[0]),Word$N(second.value[1]),
 drained.ok?1:0,absent.ok?1:0,absent.value.header.sequence,Word$N(absent.value.samples[0]),Word$N(emptyArray.value[0]),p.header.sequence];
}`

func channelDataFiles() map[string]string {
	var source, main strings.Builder
	for i, typ := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64", "boolean", "float32", "float64"} {
		word, a, b, z := "uint64(v)", typ+"(x)", typ+"(y)", typ+"(0)"
		switch typ {
		case "boolean":
			word, a, b, z = "v?1:0", "(x&1)!=0", "(y&1)!=0", "false"
		case "float32":
			word, a, b, z = "uint64(bitCast<uint32>(v))", "bitCast<float32>(uint32(x))", "bitCast<float32>(uint32(y))", "float32(0)"
		case "float64":
			word, a, b, z = "bitCast<uint64>(v)", "bitCast<float64>(x)", "bitCast<float64>(y)", "float64(0)"
		}
		source.WriteString(strings.NewReplacer("$N", fmt.Sprint(i), "$T", typ, "$WORD", word, "$A", a, "$B", b, "$ZEROS", strings.Repeat("0,", 31)+"0", "$ZERO", z).Replace(channelDataTemplate))
		fmt.Fprintf(&main, "import {Run%d} from \"./messages.kirsrc\";function Family%d(x:uint64,y:uint64):[32]uint64{return Run%d(x,y);}\n", i, i, i)
	}
	main.WriteString("function result():int64{return 0;}")
	return map[string]string{"main.kirsrc": main.String(), "messages.kirsrc": source.String()}
}
