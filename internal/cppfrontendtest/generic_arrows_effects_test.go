package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const genericArrowsEffectsSource = `
function Mark(n:int64):int64{return n;}
function Reset():void{}
function Trace():uint64{return 0;}
function Input<T extends integer>(seed:T):[3]T{Mark(1);return [seed,seed+T(1),seed+T(2)];}
function Empty<T extends integer>():[0]T{Mark(1);return [];}
function TraceArrows<T extends integer>(seed:T,empty:boolean):{trace:uint64;values:[3]T} {
  Reset();const saved=seed;
  if(empty){filter(Empty<T>(),Mark(2)==2?((v:T,i:int64):boolean=>{Mark(i+5);return true;}):((v:T,i:int64):boolean=>false));}
  else{filter(Input(seed),Mark(2)==2?((v:T,i:int64):boolean=>{Mark(i+5);return true;}):((v:T,i:int64):boolean=>false));}
  const defaulted=(v:T=T(Mark(3))):T=>{Mark(4);return v+saved;};
  const alias=defaulted;
  const first=alias(); const second=alias(seed);
  const relay=():T=>alias(); const relayAlias=relay;
  const third=relayAlias();
  return {trace:Trace(),values:[first,second,third]};
}
function Observe(seed:int64,empty:boolean):{trace:uint64;values:[3]int64}{return TraceArrows(seed,empty);}
function result():int64{return 42;}
`

func testGenericArrowsEffects(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, genericArrowsEffectsSource)
	var h, input, want strings.Builder
	fmt.Fprintf(&h, "\n#include <iostream>\nint main(){std::int64_t seed;bool empty;while(std::cin>>seed>>empty){const auto result=%s(seed,empty);std::cout<<result.F0<<' ';for(auto value:result.F1)std::cout<<value<<' ';std::cout<<'\\n';}}", symbols["Observe"])
	for cycle := 0; cycle < 8; cycle++ {
		for _, seed := range []int64{-1 << 63, -255, -1, 0, 1, 40, 255, 1<<63 - 1} {
			for _, empty := range []bool{false, true} {
				fmt.Fprintln(&input, seed, boolDigit(empty))
				var trace uint64
				mark := func(v uint64) { trace = trace*10 + v }
				mark(1)
				mark(2)
				if !empty {
					for i := uint64(0); i < 3; i++ {
						mark(i + 5)
					}
				}
				call := func(value int64, omitted bool) int64 {
					if omitted {
						mark(3)
						value = 3
					}
					mark(4)
					return value + seed
				}
				values := [3]int64{call(0, true), call(seed, false), call(0, true)}
				fmt.Fprint(&want, trace, " ")
				for _, v := range values {
					fmt.Fprint(&want, v, " ")
				}
				want.WriteByte('\n')
			}
		}
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	if t.Failed() {
		return
	}
	t.Log("128 signed-boundary/empty rows: generic anonymous predicates, omitted/provided defaults and nested bound-callable aliases preserve traces 1234434/1256734434 and three complete handwritten-Go values")
}
