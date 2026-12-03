package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const dynamicSelectionEffectsSource = dynamicAlgorithmEffectsSource + `
function FilterTrace(empty:boolean):uint64{Reset();filter(Values(empty),Mark(2)==2?IsTwo:IsTwo);return Trace();}
function SelectFirstTrace(empty:boolean):uint64{Reset();find(Values(empty),Mark(2)==2?IsTwo:IsTwo);return Trace();}
function SelectLastTrace(empty:boolean):uint64{Reset();findLast(Values(empty),Mark(2)==2?IsTwo:IsTwo);return Trace();}
function FirstOrTrace(empty:boolean):uint64{Reset();findOr(Values(empty),Mark(2)==2?IsTwo:IsTwo,Mark(3));return Trace();}
function LastOrTrace(empty:boolean):uint64{Reset();findLastOr(Values(empty),Mark(2)==2?IsTwo:IsTwo,Mark(3));return Trace();}
function DiscardSelectionStrings(empty:boolean):int64{
 const base:Array<string> = ["owned-012345678901234567890\0🐱","", "tail-012345678901234567890"];
 const xs=slice(base,0,empty?0:3);
 filter(xs,(v:string):boolean=>len(v)>0);
 find(xs,(v:string):boolean=>len(v)>0);
 findLast(xs,(v:string):boolean=>len(v)>0);
 findOr(xs,(v:string):boolean=>len(v)>0,"unused-or-missing-owned-fallback-012345678901234567890");
 findLastOr(xs,(v:string):boolean=>len(v)>0,"unused-or-missing-owned-fallback-012345678901234567890");
 return xs.length;
}`

func testDynamicSelectionEffects(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, dynamicSelectionEffectsSource)
	var harness, input, want strings.Builder
	harness.WriteString("\n#include <iostream>\nint main(){bool empty;while(std::cin>>empty){")
	for _, name := range []string{"Filter", "SelectFirst", "SelectLast", "FirstOr", "LastOr"} {
		fmt.Fprintf(&harness, "std::cout<<%s(empty)<<' ';", symbols[name+"Trace"])
	}
	fmt.Fprintf(&harness, "std::cout<<%s(empty)<<'\\n';}}\n", symbols["DiscardSelectionStrings"])
	cpp = append(cpp, []byte(harness.String())...)
	checkNativeOwnerProgram(t, cpp)
	for i := 0; i < 128; i++ {
		empty := i%2 == 0
		flag := 0
		if empty {
			flag = 1
		}
		fmt.Fprintln(&input, flag)
		for _, kind := range []string{"filter", "first", "last", "firstOr", "lastOr"} {
			var trace uint64
			mark := func(n int64) { trace = trace*10 + uint64(n) }
			mark(1)
			values := []int64{1, 2, 3}
			if empty {
				values = nil
			}
			mark(2)
			if kind == "firstOr" || kind == "lastOr" {
				mark(3)
			}
			for j := range values {
				at := j
				if kind == "last" || kind == "lastOr" {
					at = len(values) - 1 - j
				}
				n := values[at]
				mark(n + 4)
				if kind != "filter" && n == 2 {
					break
				}
			}
			fmt.Fprint(&want, trace, " ")
		}
		if empty {
			fmt.Fprintln(&want, 0)
		} else {
			fmt.Fprintln(&want, 3)
		}
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("128 repeated empty/nonempty inputs × 5 trace operations plus discarded string-array/checked-record/value results: eager fallback and reverse/short-circuit order")
}
