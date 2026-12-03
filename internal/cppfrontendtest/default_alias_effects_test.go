package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const defaultAliasEffectsSource = `
function Mark(n:int64):int64{return n;}
function Reset():void{}
function Trace():uint64{return 0;}
function Named(a:int64=Mark(1),b:int64=Mark(2)):int64{return a*10+b;}
function Own(Own:int64=Mark(3)):int64{return Own;}
function Void(value:int64=Mark(4)):void{Mark(value+1);}
function Observe(seed:int64,omit:boolean):{trace:uint64;values:[6]int64} {
  Reset();const named=Named;const alias=named;const chain=alias;
  const before=int64(Trace());let a=0;let b=0;let c=0;
  {const Named=(a:int64=99,b:int64=99):int64=>a+b;a=omit?alias():alias(Mark(5),Mark(6));b=(chain)(Mark(7));}
  const relay=(value:int64=Mark(8)):int64=>alias(value);const relayAlias=relay;const relayed=(relayAlias)();
  const own=Own;const ownAlias=own;{const Own=0;c=ownAlias();}
  const voidfn=Void;const voidAlias=voidfn;(voidAlias)();
  const saved=seed;const local=(value:int64=saved):int64=>value;const localAlias=local;
  return {trace:Trace(),values:[before,a,b,relayed,c,(localAlias)()]};
}
function result():int64{return 42;}
`

func testDefaultAliasEffects(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, defaultAliasEffectsSource)
	h := fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t seed;bool omit;while(std::cin>>seed>>omit){const auto result=%s(seed,omit);std::cout<<result.F0<<' ';for(const auto value:result.F1)std::cout<<value<<' ';std::cout<<'\\n';}}", symbols["Observe"])
	var input, want strings.Builder
	for cycle := 0; cycle < 8; cycle++ {
		for _, seed := range []int64{-1 << 63, -255, -1, 0, 1, 40, 255, 1<<63 - 1} {
			for _, omit := range []bool{false, true} {
				fmt.Fprintln(&input, seed, boolDigit(omit))
				var trace uint64
				mark := func(n int64) int64 { trace = trace*10 + uint64(n); return n }
				before := int64(trace)
				a := int64(0)
				if omit {
					a = mark(1)*10 + mark(2)
				} else {
					a = mark(5)*10 + mark(6)
				}
				b := mark(7)*10 + mark(2)
				relayed := mark(8)*10 + mark(2)
				own := mark(3)
				mark(mark(4) + 1)
				fmt.Fprint(&want, trace, " ")
				for _, v := range []int64{before, a, b, relayed, own, seed} {
					fmt.Fprint(&want, v, " ")
				}
				want.WriteByte('\n')
			}
		}
	}
	checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	if !t.Failed() {
		t.Log("128 signed-boundary/omission rows: six complete values and traces 127282345/567282345 match handwritten Go; alias creation skips defaults, supplied operands precede omitted defaults, lexical shadows preserve identity, nested and void aliases retain order")
	}
}
