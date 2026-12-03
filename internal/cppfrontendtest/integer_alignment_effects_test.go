package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

func testIntegerAlignmentEffects(t *testing.T) {
	files := map[string]string{
		"core.kirsrc": `function isAligned(n:uint64,a:uint64):boolean{return true;}export function UserOverride():boolean{return isAligned(uint64(0),uint64(0));}`,
		"main.kirsrc": `import {UserOverride} from "./core.kirsrc";import cpp {Reset,Next,Calls,Traceuint64} from "output";
function Value(x:int64):uint64{Traceuint64(uint64(100));Next();return uint64(x);}
function Boundary(x:int64):uint64{Traceuint64(uint64(200));Next();return x%3==0?uint64(0):x%3==1?uint64(3):uint64(16);}
function Evaluate(x:int64):string{Reset();const c=tryBitCeil(Value(x));const up=tryAlignUp(Value(x),Boundary(x));const down=tryAlignDown(Value(x),Boundary(x));const query=isAligned(Value(x),Boundary(x));const maybe=x%2==0?tryAlignUp(Value(x),Boundary(x)):tryAlignUp(uint64(x),uint64(16));
const values:[9]uint64=[c.ok?uint64(1):uint64(0),c.value,up.ok?uint64(1):uint64(0),up.value,down.ok?uint64(1):uint64(0),down.value,query?uint64(1):uint64(0),maybe.ok?uint64(1):uint64(0),maybe.value];
return values.map((v:uint64):string=>formatInteger(v)).join("|")+"|"+(UserOverride()?"1":"0")+"|"+formatInteger(Calls());}function result():int64{return 0;}`,
	}
	var bindings []outBinding
	for _, b := range outResultBindings() {
		if b.Name == "Reset" || b.Name == "Next" || b.Name == "Calls" {
			bindings = append(bindings, b)
		}
	}
	for _, b := range optionalKnownBindings() {
		if b.Name == "Traceuint64" {
			bindings = append(bindings, b)
		}
	}
	checkMutableNativeFiles(t, files, bindings, "testdata/out_result.c", "testdata/out_result.cpp", func(x int64) string {
		var out strings.Builder
		fmt.Fprint(&out, "100 ")
		calls := 7
		for i := 0; i < 3; i++ {
			fmt.Fprint(&out, "100 200 ")
		}
		if x%2 == 0 {
			calls += 2
			fmt.Fprint(&out, "100 200 ")
		}
		a := uint64(16)
		if x%3 == 0 {
			a = 0
		} else if x%3 == 1 {
			a = 3
		}
		values := integerAlignmentExpected(uint64(x), a, 64)
		maybe := values
		if x%2 != 0 {
			maybe = integerAlignmentExpected(uint64(x), 16, 64)
		}
		fmt.Fprint(&out, strings.Join(append(values, maybe[2], maybe[3]), "|"), "|1|", calls)
		return out.String()
	})
}
