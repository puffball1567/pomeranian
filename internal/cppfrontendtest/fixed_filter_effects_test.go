package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const fixedFilterEffectsSource = dynamicAlgorithmEffectsSource + `
function FixedValues():[3]int64{Mark(1);return [1,2,3];}
function FixedEmpty():[0]int64{Mark(1);return [];}
function FixedTrace(empty:boolean):uint64 {
  Reset();
  if(empty){filter(FixedEmpty(),Mark(2)==2?IsTwo:IsTwo);}
  else{filter(FixedValues(),Mark(2)==2?IsTwo:IsTwo);}
  return Trace();
}
function CapturedFixedTrace(empty:boolean):uint64 {
  Reset();const limit=Mark(2);
  if(empty){filter(FixedEmpty(),(v:int64,i:int64):boolean=>{Mark(i+5);return v==limit;});}
  else{filter(FixedValues(),(v:int64,i:int64):boolean=>{Mark(i+5);return v==limit;});}
  return Trace();
}
function DiscardFixedStrings():int64 {
  const xs=["owned-012345678901234567890\0🐱","", "tail-012345678901234567890"];
  filter(xs,(v:string):boolean=>len(v)>0);
  filter(xs,(v:string):boolean=>false);
  return len(xs);
}
`

func testFixedFilterEffects(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, fixedFilterEffectsSource)
	h := fmt.Sprintf("\n#include <iostream>\nint main(){bool empty;while(std::cin>>empty){std::cout<<%s(empty)<<' '<<%s(empty)<<' '<<%s()<<'\\n';}}", symbols["FixedTrace"], symbols["CapturedFixedTrace"], symbols["DiscardFixedStrings"])
	var input, want strings.Builder
	for i := 0; i < 128; i++ {
		empty := i%2 == 0
		fmt.Fprintln(&input, boolDigit(empty))
		for _, captured := range []bool{false, true} {
			var trace uint64
			mark := func(v uint64) { trace = trace*10 + v }
			if captured {
				mark(2)
			}
			mark(1)
			if !captured {
				mark(2)
			}
			if !empty {
				for j := uint64(0); j < 3; j++ {
					mark(j + 5)
				}
			}
			fmt.Fprint(&want, trace, " ")
		}
		fmt.Fprintln(&want, 3)
	}
	checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("128 empty/nonempty rows preserve input-before-callback evaluation, preexisting captured values and forward visits: traces 12/12567 and 21/21567; discarded owning results release automatically")
}
