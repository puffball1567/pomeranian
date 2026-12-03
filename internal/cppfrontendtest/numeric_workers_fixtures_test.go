package cppfrontendtest

import (
	"fmt"
	"strings"
)

// The queue fits the entire response before join; the caller never races with
// the worker for request words or needs to drain a partially produced response.
const numericWorkerFields = 430
const numericWorkerQueue = 512

type numericWriter struct {
	strings.Builder
	fields int
}

func (w *numericWriter) scalar(expression string) {
	fmt.Fprintf(&w.Builder, "count+=Output(pipe,uint64(%s));\n", expression)
	w.fields++
}
func (w *numericWriter) checked(expression, flag string) {
	fmt.Fprintf(&w.Builder, "{const r=%s;\n", expression)
	w.scalar("r." + flag + "?1:0")
	w.scalar("r.value")
	w.WriteString("}\n")
}

func numericWorkerFiles() map[string]string {
	var source strings.Builder
	source.WriteString(`function Output(pipe:Channel<uint64>,value:uint64):uint64{return channelSend(pipe,value)?1:0;}`)
	count := 0
	for _, width := range []int{64, 32} {
		var w numericWriter
		fmt.Fprintf(&w.Builder, "function Float%d(pipe:Channel<uint64>,raw:uint64):uint64{const value=bitCast<float%d>(uint%d(raw));let count:uint64=0;\n", width, width, width)
		for _, op := range []string{"abs", "floor", "ceil", "trunc", "round"} {
			fmt.Fprintf(&w.Builder, "{const v=%s(value);\n", op)
			canonical := "9221120237041090560"
			if width == 32 {
				canonical = "2143289344"
			}
			w.scalar(fmt.Sprintf("isNaN(v)?uint64(%s):uint64(bitCast<uint%d>(v))", canonical, width))
			w.WriteString("}\n")
		}
		for _, to := range collectionFixtures()[:8] {
			w.checked("tryInteger<"+to.name+">(value)", "ok")
		}
		w.WriteString("return count;}\n")
		source.WriteString(w.String())
		count += w.fields
	}
	for index, t := range collectionFixtures()[:8] {
		var w numericWriter
		// Forwarding and reconstruction exercise scalar checked records across calls.
		fmt.Fprintf(&source, "function Checked%s(value:%s):{ok:boolean,value:int8}{return tryInteger<int8>(value);}", t.name, t.name)
		fmt.Fprintf(&source, "function Snapshot%s(r:{ok:boolean,value:%s}):{ok:boolean,value:%s}{return {ok:r.ok,value:r.value};}", t.name, t.name, t.name)
		fmt.Fprintf(&source, "function Overflow%s(a:%s,b:%s):{overflow:boolean,value:%s}{return checkedAdd(a,b);}", t.name, t.name, t.name, t.name)
		fmt.Fprintf(&w.Builder, "function Integer%s(pipe:Channel<uint64>,x:uint64,y:uint64):uint64{const a=%s(x);const b=%s(y);let count:uint64=0;\n", t.name, t.name, t.name)
		w.checked("Overflow"+t.name+"(a,b)", "overflow")
		for _, op := range []string{"checkedSub", "checkedMul"} {
			w.checked(op+"(a,b)", "overflow")
		}
		for _, op := range []string{"tryDiv", "tryRem"} {
			w.checked("Snapshot"+t.name+"("+op+"(a,b))", "ok")
		}
		for _, op := range []string{"tryNeg", "tryAbs"} {
			w.checked(op+"(a)", "ok")
		}
		for _, op := range []string{"saturatingNeg", "saturatingAbs"} {
			w.scalar(op + "(a)")
		}
		for _, to := range collectionFixtures()[:8] {
			checked := "tryInteger<" + to.name + ">(a)"
			if to.name == "int8" {
				checked = "Checked" + t.name + "(a)"
			}
			w.checked(checked, "ok")
			w.scalar("saturatingInteger<" + to.name + ">(a)")
		}
		w.scalar("midpoint(a,b)")
		w.checked("tryGcd(a,b)", "ok")
		w.checked("tryLcm(a,b)", "ok")
		if index >= 4 {
			w.checked("tryBitCeil(a)", "ok")
			w.checked("tryAlignUp(a,b)", "ok")
			w.checked("tryAlignDown(a,b)", "ok")
			w.scalar("isAligned(a,b)?1:0")
		}
		w.WriteString("return count;}\n")
		source.WriteString(w.String())
		count += w.fields
	}
	if count != numericWorkerFields {
		panic(fmt.Sprintf("numeric response size %d", count))
	}
	source.WriteString(`export function Work(pipe:Channel<uint64>):uint64{
 const a=channelReceive(pipe);const b=channelReceive(pipe);const x=channelReceive(pipe);const y=channelReceive(pipe);
 if(!a.ok||!b.ok||!x.ok||!y.ok){return 0;}
 let count=Float64(pipe,a.value);count+=Float32(pipe,b.value);`)
	for _, t := range collectionFixtures()[:8] {
		fmt.Fprintf(&source, "count+=Integer%s(pipe,x.value,y.value);", t.name)
	}
	source.WriteString("return count;}")
	size := numericWorkerFields + 4
	zeros := strings.TrimSuffix(strings.Repeat("0,", size), ",")
	main := fmt.Sprintf(`import {Work} from "./numeric.kirsrc";
function Run(a:uint64,b:uint32,x:uint64,y:uint64):[%d]uint64{
 let out:[%d]uint64=[%s];const pipe=new Channel<uint64>(%d);const job=startTask(Work,pipe);
 if(!channelHas(pipe)||!taskHas(job)){channelClose(pipe);return out;}
 const sent=channelSend(pipe,a)&&channelSend(pipe,uint64(b))&&channelSend(pipe,x)&&channelSend(pipe,y);
 if(!sent){channelClose(pipe);}const done=taskJoin(job);channelClose(pipe);
 for(let i=0;i<%d;i++){const r=channelReceive(pipe);out[i]=r.value;}
 out[%d]=done.ok?1:0;out[%d]=done.value;out[%d]=!channelReceive(pipe).ok?1:0;out[%d]=sent?1:0;return out;
}function result():int64{return 0;}`, size, size, zeros, numericWorkerQueue, numericWorkerFields, numericWorkerFields, numericWorkerFields+1, numericWorkerFields+2, numericWorkerFields+3)
	return map[string]string{"numeric.kirsrc": source.String(), "main.kirsrc": main}
}
