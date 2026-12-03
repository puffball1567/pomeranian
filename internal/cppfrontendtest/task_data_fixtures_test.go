package cppfrontendtest

import (
	"fmt"
	"strings"
)

const taskDataFamilyTemplate = `
type Packet$N={samples:[3]$T,header:{active:boolean,sequence:uint64}};
function Word$N(v:$T):uint64{return $WORD;}
function Rotate$N(a:[3]$T):[3]$T{let b=a;const first=b[0];b[0]=b[1];b[1]=b[2];b[2]=first;return b;}
function Process$N(p:Packet$N):Packet$N{let q=p;q.samples=Rotate$N(p.samples);q.header.sequence+=1;q.header.active=!q.header.active;return {...q};}
function Rebind$N(job:Task<Packet$N>,p:Packet$N):Task<Packet$N>{job=startTask(Process$N,p);return job;}
export function Run$N(x:uint64,y:uint64):[32]uint64{
 const a=$A;const b=$B;const zero=$ZERO;
 let input:[3]$T=[a,b,zero];let arrayJob:Task<[3]$T>=startTask(Rotate$N,input);const arrayAlias=arrayJob;input[0]=b;
 const first=taskJoin(arrayJob);const again=taskJoin(arrayAlias);arrayJob=null;const retained=taskJoin(arrayAlias);
 let changed=taskJoin(arrayAlias);changed.value[0]=a;const isolated=taskJoin(arrayAlias);
 let p:Packet$N={samples:[a,b,zero],header:{active:true,sequence:x}};
 const recordJob=startTask(Process$N,p);p.header.sequence=y;p.samples[1]=a;const result=taskJoin(recordJob);const repeated=taskJoin(recordJob);
 const replacement=Rebind$N(recordJob,p);const original=taskJoin(recordJob);const fresh=taskJoin(replacement);
 const selected=taskJoin((x&1)==0?recordJob:replacement);
 const empty:Task<Packet$N>=null;const absent=taskJoin(empty);const emptyArray:Task<[3]$T>=null;const noArray=taskJoin(emptyArray);
 return [first.ok?1:0,Word$N(first.value[0]),Word$N(first.value[1]),Word$N(first.value[2]),Word$N(again.value[2]),Word$N(retained.value[0]),Word$N(isolated.value[0]),
 result.ok?1:0,result.value.header.active?1:0,result.value.header.sequence,Word$N(result.value.samples[0]),Word$N(result.value.samples[1]),Word$N(result.value.samples[2]),Word$N(repeated.value.samples[0]),
 original.value.header.sequence,fresh.value.header.sequence,Word$N(fresh.value.samples[0]),selected.value.header.sequence,
 absent.ok?1:0,absent.value.header.active?1:0,absent.value.header.sequence,Word$N(absent.value.samples[0]),Word$N(absent.value.samples[1]),Word$N(absent.value.samples[2]),
 noArray.ok?1:0,Word$N(noArray.value[0]),Word$N(noArray.value[1]),Word$N(noArray.value[2]),uint64(len(noArray.value)),Word$N(input[0]),p.header.sequence,Word$N(changed.value[0])];
}`

func taskDataFiles() map[string]string {
	var source, main strings.Builder
	names := []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64", "boolean", "float32", "float64"}
	for i, typ := range names {
		word, a, b, z := "uint64(v)", typ+"(x)", typ+"(y)", typ+"(0)"
		switch typ {
		case "boolean":
			word, a, b, z = "v?1:0", "(x&1)!=0", "(y&1)!=0", "false"
		case "float32":
			word, a, b, z = "uint64(bitCast<uint32>(v))", "bitCast<float32>(uint32(x))", "bitCast<float32>(uint32(y))", "float32(0)"
		case "float64":
			word, a, b, z = "bitCast<uint64>(v)", "bitCast<float64>(x)", "bitCast<float64>(y)", "float64(0)"
		}
		source.WriteString(strings.NewReplacer("$N", fmt.Sprint(i), "$T", typ, "$WORD", word, "$A", a, "$B", b, "$ZERO", z).Replace(taskDataFamilyTemplate))
		fmt.Fprintf(&main, "import {Run%d} from \"./values.kirsrc\";function Family%d(x:uint64,y:uint64):[32]uint64{return Run%d(x,y);}\n", i, i, i)
	}
	main.WriteString("function result():int64{return 0;}")
	return map[string]string{"main.kirsrc": main.String(), "values.kirsrc": source.String()}
}
