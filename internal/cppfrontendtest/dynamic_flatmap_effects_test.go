package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const dynamicFlatMapEffectsSource = `
function Mark(n:int64):int64{return n;}
function Trace():uint64{return 0;}
function Reset():void{}
function Input(n:int64):Array<int64>{Mark(1);const xs:Array<int64> = [1,2,3];return slice(xs,0,n);}
function Chunk(v:int64,i:int64):Array<int64>{Mark(v+4);if(i%2==0){return [];}return [v,i];}
function FixedChunk(v:int64):[0]int64{Mark(v+4);return [];}
function DynamicTrace(n:int64):uint64{Reset();flatMap(Input(n),Mark(2)==2?Chunk:Chunk);return Trace();}
function FixedTrace(n:int64):uint64{Reset();flatMap(Input(n),Mark(2)==2?FixedChunk:FixedChunk);return Trace();}
function DiscardStrings(n:int64):int64{
 const base:Array<string> = ["owned\0🐱-012345678901234567890","", "tail-012345678901234567890"];
 const xs=slice(base,0,n);const suffix="captured-owned-012345678901234567890";
 flatMap(xs,(s:string):[2]string=>[s,s+suffix]);
 flatMap(xs,(s:string):Array<string> => {if(len(s)==0){return [];}return [s,s+suffix];});
 return len(arrayRead(xs,0).value)+xs.length;
}
function result():int64{return 0;}`

func testDynamicFlatMapEffects(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, dynamicFlatMapEffectsSource)
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n;while(std::cin>>n)std::cout<<%s(n)<<' '<<%s(n)<<' '<<%s(n)<<'\\n';}\n", symbols["DynamicTrace"], symbols["FixedTrace"], symbols["DiscardStrings"]))...)
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	for i := 0; i < 128; i++ {
		n := i % 4
		fmt.Fprintln(&input, n)
		trace := uint64(12)
		for v := 1; v <= n; v++ {
			trace = trace*10 + uint64(v+4)
		}
		score := n
		if n > 0 {
			score += len("owned\x00🐱-012345678901234567890")
		}
		fmt.Fprintln(&want, trace, trace, score)
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("128 repeated rows (four distinct lengths): input/callback order, all empty-chunk callback visits, discarded fixed/dynamic string chunks")
}
