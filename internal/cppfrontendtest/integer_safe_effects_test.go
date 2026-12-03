package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

func testIntegerSafeEffects(t *testing.T) {
	files := map[string]string{
		"core.kirsrc": `function tryDiv(a:int64,b:int64):int64{return a+b;}export function UserOverride():int64{return tryDiv(20,22);}`,
		"main.kirsrc": `import {UserOverride} from "./core.kirsrc";import cpp {Reset,Next,Calls,Traceuint64} from "output";
function Left(x:int64):int64{Traceuint64(uint64(100));Next();return x;}
function Right(x:int64):int64{Traceuint64(uint64(200));Next();return x%3==0?0:x%3==1?-1:2;}
function Evaluate(x:int64):string{Reset();const d=tryDiv(Left(x),Right(x));const r=tryRem(Left(x),Right(x));const n=tryNeg(Left(x));const a=tryAbs(Left(x));const sn=saturatingNeg(Left(x));const sa=saturatingAbs(Left(x));const maybe=x%2==0?tryAbs(Left(x)):tryAbs(x);
const values:[10]uint64=[d.ok?uint64(1):uint64(0),uint64(d.value),r.ok?uint64(1):uint64(0),uint64(r.value),n.ok?uint64(1):uint64(0),uint64(n.value),a.ok?uint64(1):uint64(0),uint64(a.value),uint64(sn),uint64(sa)];
return values.map((v:uint64):string=>formatInteger(v)).join("|")+"|"+formatInteger(uint64(maybe.value))+"|"+formatInteger(UserOverride())+"|"+formatInteger(Calls());}
function result():int64{return 0;}`,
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
		trace := []int{100, 200, 100, 200, 100, 100, 100, 100}
		if x%2 == 0 {
			trace = append(trace, 100)
		}
		for _, v := range trace {
			fmt.Fprint(&out, v, " ")
		}
		b := int64(2)
		if x%3 == 0 {
			b = 0
		} else if x%3 == 1 {
			b = -1
		}
		values := integerSafeExpected(uint64(x), uint64(b), 64, true)
		fmt.Fprint(&out, strings.Join(values, "|"), "|", values[7], "|42|", len(trace))
		return out.String()
	})
}
