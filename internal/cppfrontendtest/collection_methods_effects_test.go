package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

func testCollectionMethodEffects(t *testing.T) {
	files := map[string]string{
		"core.kirsrc": `import cpp {Next,Traceuint64} from "output";function map(this:Array<uint64>,v:uint64):uint64{Traceuint64(uint64(700));return v+Next();}export function Custom():uint64{const xs:Array<uint64>=[1];return xs.map(Next());}`,
		"main.kirsrc": `import {Custom} from "./core.kirsrc";import cpp {Reset,Next,Calls,Traceuint64} from "output";
function Get():Array<uint64>{Traceuint64(uint64(100));const a=Next();const b=Next();return [a,b];}
function More():Array<uint64>{Traceuint64(uint64(200));const a=Next();const b=Next();return [a,b];}
function Mapper(v:uint64,i:int64):uint64{Traceuint64(v);return v+Next();}
function Seed():uint64{Traceuint64(uint64(300));return Next();}
function Word():string{Traceuint64(uint64(400));Next();return "owned-ababa-012345678901234567890123456789\0\xff";}
function Needle():string{Traceuint64(uint64(500));Next();return "aba";}
function Replacement():string{Traceuint64(uint64(600));Next();return "$$\0";}
function Plain(v:uint64):uint64{Traceuint64(uint64(900));return v+1;}
class API{get map():(v:uint64)=>uint64{Traceuint64(uint64(800));return Plain;}}
function Evaluate(x:int64):string{Reset();Get().concat(More()).map(Mapper).filter((v:uint64,i:int64):boolean=>i%2==0).forEach((v:uint64):void=>Traceuint64(v));
Traceuint64(Get().reduce((acc:uint64,v:uint64):uint64=>{Traceuint64(v);return acc+v;},Seed()));
const text=Word().replace(Needle(),Replacement());Word().concat(Replacement());Traceuint64(Word().includes(Needle(),int64(Next()))?uint64(1):uint64(0));
Traceuint64(Custom());Traceuint64(new API().map(Next()));
const found=Get().some((v:uint64,i:int64):boolean=>{Traceuint64(v);Next();return i==0;});Traceuint64(found?uint64(1):uint64(0));
if(x<0){Get().toReversed().forEach((v:uint64):void=>Traceuint64(v));}else{Get().slice(1).forEach((v:uint64):void=>Traceuint64(v));}
return text+"|"+formatInteger(Calls());}function result():int64{return 0;}`,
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
		var calls uint64
		next := func() uint64 { calls++; return calls }
		trace := func(v ...uint64) {
			for _, n := range v {
				fmt.Fprint(&out, n, " ")
			}
		}
		get := func() []uint64 { trace(100); a, b := next(), next(); return []uint64{a, b} }
		more := func() []uint64 { trace(200); a, b := next(), next(); return []uint64{a, b} }
		values := get()
		values = append(values, more()...)
		mapped := make([]uint64, len(values))
		for i, v := range values {
			trace(v)
			mapped[i] = v + next()
		}
		for i, v := range mapped {
			if i%2 == 0 {
				trace(v)
			}
		}
		values = get()
		trace(300)
		sum := next()
		for _, v := range values {
			trace(v)
			sum += v
		}
		trace(sum)
		word := func() string { trace(400); next(); return "owned-ababa-012345678901234567890123456789\x00\xff" }
		needle := func() string { trace(500); next(); return "aba" }
		replacement := func() string { trace(600); next(); return "$$\x00" }
		s := word()
		n, r := needle(), replacement()
		text := strings.Replace(s, n, r, 1)
		word()
		replacement()
		s = word()
		n = needle()
		position := int64(next())
		found := stringPositionOracle(s, n, position).includes
		if found {
			trace(1)
		} else {
			trace(0)
		}
		argument := next()
		trace(700)
		trace(argument + next())
		trace(800)
		argument = next()
		trace(900)
		trace(argument + 1)
		values = get()
		trace(values[0])
		next()
		trace(1)
		values = get()
		if x < 0 {
			trace(values[1], values[0])
		} else {
			trace(values[1])
		}
		fmt.Fprint(&out, text, "|", calls)
		return out.String()
	})
}
