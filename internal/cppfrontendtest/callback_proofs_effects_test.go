package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const callbackProofEffectsSource = `
function Mark(n:int64):int64{return n;}
function Reset():void{}
function Trace():uint64{return 0;}
function A(v:int64,i:int64):int64{Mark(5);return v+10+i;}
function B(v:int64,i:int64):int64{Mark(6);return v+20+i;}
function Visit(v:int64,i:int64):void{Mark(7);}
function Make(flag:boolean):(v:int64,i:int64)=>int64{Mark(1);return flag?A:B;}
function Values(seed:int64):Array<int64>{Mark(2);return [seed,seed+1];}
function Observe(seed:int64,flag:boolean):{trace:uint64;values:[4]Array<int64>} {
  Reset();const cb=Make(flag)??A;const alias=cb;
  const xs=Values(seed);const mapped=map(xs,alias);
  const captured=():Array<int64>=>map(xs,alias);const saved=captured;const again=saved();
  const withDefault=(p:(v:int64,i:int64)=>int64=alias):Array<int64>=>map(xs,p??alias);
  const fallback=withDefault;const defaulted=fallback();const supplied=fallback(flag?B:A);
  const visit=Visit;forEach(xs,visit);
  return {trace:Trace(),values:[mapped,again,defaulted,supplied]};
}
function result():int64{return 42;}
`

func testCallbackProofEffects(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, callbackProofEffectsSource)
	var h, input, want strings.Builder
	fmt.Fprintf(&h, "\n#include <iostream>\nint main(){std::int64_t seed;bool flag;while(std::cin>>seed>>flag){const auto r=%s(seed,flag);std::cout<<r.F0<<' ';for(const auto& row:r.F1){std::cout<<row.size()<<' ';for(auto v:row)std::cout<<static_cast<std::uint64_t>(v)<<' ';}std::cout<<'\\n';}}", symbols["Observe"])
	for cycle := 0; cycle < 8; cycle++ {
		for _, seed := range []int64{-1 << 63, -255, -1, 0, 1, 40, 255, 1<<63 - 1} {
			for _, flag := range []bool{false, true} {
				fmt.Fprintln(&input, seed, boolDigit(flag))
				var trace uint64
				mark := func(v uint64) { trace = trace*10 + v }
				mark(1)
				mark(2)
				var rows [][]int64
				for pass := 0; pass < 4; pass++ {
					useA := flag
					if pass == 3 {
						useA = !flag
					}
					var values []int64
					for i, v := range []int64{seed, seed + 1} {
						offset := int64(20)
						if useA {
							mark(5)
							offset = 10
						} else {
							mark(6)
						}
						values = append(values, v+offset+int64(i))
					}
					rows = append(rows, values)
				}
				mark(7)
				mark(7)
				fmt.Fprint(&want, trace, " ")
				for _, values := range rows {
					writeGenericCollectionValues(&want, values)
				}
				want.WriteByte('\n')
			}
		}
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	if !t.Failed() {
		t.Log("128 signed-boundary/selection rows: four complete arrays and traces 125555556677/126666665577 match handwritten Go; initializer executes once, original selected pointer survives aliases/captures/defaults, supplied callbacks override saved values and void aliases visit every element")
	}
}
