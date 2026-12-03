package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

func testIntegerNumberTheoryEffects(t *testing.T) {
	files := map[string]string{
		"core.kirsrc": `function midpoint(a:int64,b:int64):int64{return a+b;}export function UserOverride():int64{return midpoint(20,22);}`,
		"main.kirsrc": `import {UserOverride} from "./core.kirsrc";import cpp {Reset,Next,Calls,Traceuint64} from "output";
function Left(x:int64):int64{Traceuint64(uint64(100));Next();return x;}
function Right(x:int64):int64{Traceuint64(uint64(200));Next();return x%3==0?0:x%3==1?42:-1;}
function Evaluate(x:int64):string{Reset();const m=midpoint(Left(x),Right(x));const g=tryGcd(Left(x),Right(x));const l=tryLcm(Left(x),Right(x));const maybe=x%2==0?midpoint(Left(x),Right(x)):midpoint(x,0);
const values:[6]uint64=[uint64(m),g.ok?uint64(1):uint64(0),uint64(g.value),l.ok?uint64(1):uint64(0),uint64(l.value),uint64(maybe)];
return values.map((v:uint64):string=>formatInteger(v)).join("|")+"|"+formatInteger(UserOverride())+"|"+formatInteger(Calls());}function result():int64{return 0;}`,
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
		calls := 6
		if x%2 == 0 {
			calls = 8
		}
		for i := 0; i < calls; i += 2 {
			fmt.Fprint(&out, "100 200 ")
		}
		b := int64(-1)
		if x%3 == 0 {
			b = 0
		} else if x%3 == 1 {
			b = 42
		}
		values := integerNumberTheoryExpected(uint64(x), uint64(b), 64, true)
		maybe := values[0]
		if x%2 != 0 {
			maybe = integerNumberTheoryExpected(uint64(x), 0, 64, true)[0]
		}
		fmt.Fprint(&out, strings.Join(values, "|"), "|", maybe, "|42|", calls)
		return out.String()
	})
}
