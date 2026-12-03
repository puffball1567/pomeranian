package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const dynamicAlgorithmEffectsSource = `
function Mark(n:int64):int64{return n;}
function Trace():uint64{return 0;}
function Reset():void{}
function Values(empty:boolean):Array<int64>{Mark(1);if(empty){return [];}return [1,2,3];}
function Mapper(n:int64):int64{Mark(4);return n+1;}
function Fold(a:int64,n:int64,i:int64):int64{Mark(n+4);return a*7+n+i;}
function Each(n:int64):void{Mark(n+4);}
function IsSmall(n:int64):boolean{Mark(n+4);return n<2;}
function IsTwo(n:int64):boolean{Mark(n+4);return n==2;}
function MapTrace(empty:boolean):uint64{Reset();map(Values(empty),Mark(2)==2?Mapper:Mapper);return Trace();}
function ReduceTrace(empty:boolean):uint64{Reset();reduce(Values(empty),Mark(2)==2?Fold:Fold,Mark(3));return Trace();}
function RightTrace(empty:boolean):uint64{Reset();reduceRight(Values(empty),Mark(2)==2?Fold:Fold,Mark(3));return Trace();}
function EveryTrace(empty:boolean):uint64{Reset();every(Values(empty),Mark(2)==2?IsSmall:IsSmall);return Trace();}
function SomeTrace(empty:boolean):uint64{Reset();some(Values(empty),Mark(2)==2?IsTwo:IsTwo);return Trace();}
function FirstTrace(empty:boolean):uint64{Reset();findIndex(Values(empty),Mark(2)==2?IsTwo:IsTwo);return Trace();}
function LastTrace(empty:boolean):uint64{Reset();findLastIndex(Values(empty),Mark(2)==2?IsTwo:IsTwo);return Trace();}
function CountTrace(empty:boolean):uint64{Reset();countIf(Values(empty),Mark(2)==2?IsTwo:IsTwo);return Trace();}
function EachTrace(empty:boolean):uint64{Reset();forEach(Values(empty),Mark(2)==2?Each:Each);return Trace();}
function result():int64{return 0;}`

func testDynamicAlgorithmsEffects(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, dynamicAlgorithmEffectsSource)
	var harness, input, want strings.Builder
	harness.WriteString("\n#include <iostream>\nint main(){bool empty=false;while(std::cin>>empty){")
	for _, name := range []string{"Map", "Reduce", "Right", "Every", "Some", "First", "Last", "Count", "Each"} {
		fmt.Fprintf(&harness, "std::cout<<%s(empty)<<' ';", symbols[name+"Trace"])
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	cpp = enumMapKeyChecked(append(cpp, []byte(harness.String())...))
	checkNativeOwnerProgram(t, cpp)
	for i := 0; i < 128; i++ {
		empty := i%2 == 0
		flag := 0
		if empty {
			flag = 1
		}
		fmt.Fprintln(&input, flag)
		for _, kind := range []string{"map", "reduce", "right", "every", "some", "first", "last", "count", "each"} {
			trace := uint64(0)
			mark := func(n int64) { trace = trace*10 + uint64(n) }
			mark(1)
			values := []int64{1, 2, 3}
			if empty {
				values = nil
			}
			mark(2)
			if kind == "reduce" || kind == "right" {
				mark(3)
			}
			for j := range values {
				at := j
				if kind == "right" || kind == "last" {
					at = len(values) - 1 - j
				}
				n := values[at]
				if kind == "map" {
					mark(4)
				} else {
					mark(n + 4)
				}
				if kind == "every" && n >= 2 || (kind == "some" || kind == "first" || kind == "last") && n == 2 {
					break
				}
			}
			fmt.Fprint(&want, trace, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("128 repeated empty/nonempty inputs × 9 operations: source/callback/seed order, discarded results and exact short-circuit callback counts")
}
