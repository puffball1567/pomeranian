package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

func testSavedRestFunctionEffects(t *testing.T) {
	files := map[string]string{
		"core.kirsrc": `import cpp {Next,Traceuint64} from "output";function Seed():uint64{return Next();}export function Log(v:uint64=Seed(),copy:uint64=v+Seed(),...xs:Array<uint64>):Array<uint64>{Traceuint64(v);Traceuint64(copy);for(const n of xs){Traceuint64(n);}return [v,copy,...xs];}export function Text<T extends comparable=string>(head:T,...xs:Array<T>):Array<T>{Traceuint64(uint64(len(xs)));return [head,...xs];}`,
		"api.kirsrc":  `export {Log as Write,Text} from "./core.kirsrc";`,
		"main.kirsrc": `import {Write} from "./api.kirsrc";import * as API from "./api.kirsrc";import cpp {Reset,Next,Calls,Traceuint64} from "output";
function Seed():uint64{return uint64(999);}function More():Array<uint64>{const a=Next();const b=Next();return [a,b];}
class Recorder{static Log(v:uint64=Next(),...xs:Array<uint64>):void{Traceuint64(uint64(100));Traceuint64(v);for(const n of xs){Traceuint64(n);}}static get missing():(v:uint64)=>void{Next();return null;}}
function Evaluate(x:int64):string{Reset();const f=Write;const alias=f;alias?.();(alias)(Next(),Next(),Next(),...More(),Next());
const nested=():void=>{const g=alias;g?.(Next(),Next(),...More());};nested();
const saved=Recorder["Log"];const copy=saved;saved?.();copy(Next(),...More());
const missing=Recorder.missing;missing?.(Next());
const echo=API.Text;const text=echo("owned-012345678901234567890123456789\0\xff","tail");echo?.("optional-owned-01234567890123456789",...text);
if(x<0){const Write=0;alias(Next());}else{alias?.(Next(),Next(),...More());}
return arrayRead(text,0).value+"|"+arrayRead(text,1).value+"|"+formatInteger(Calls());}function result():int64{return 0;}`,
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
		trace := func(values ...uint64) {
			for _, v := range values {
				fmt.Fprint(&out, v, " ")
			}
		}
		more := func() []uint64 { a, b := next(), next(); return []uint64{a, b} }
		log := func(v, copy uint64, values ...uint64) { trace(v, copy); trace(values...) }
		alias := log
		v := next()
		alias(v, v+next())
		v, copy, first := next(), next(), next()
		values := append([]uint64{first}, more()...)
		values = append(values, next())
		alias(v, copy, values...)
		nested := func() { g := alias; v, copy := next(), next(); g(v, copy, more()...) }
		nested()
		saved := func(v uint64, values ...uint64) { trace(100, v); trace(values...) }
		staticAlias := saved
		saved(next())
		v = next()
		staticAlias(v, more()...)
		next() // The saved getter result is null; the argument is suppressed.
		echo := func(head string, values ...string) []string {
			trace(uint64(len(values)))
			return append([]string{head}, values...)
		}
		text := echo("owned-012345678901234567890123456789\x00\xff", "tail")
		echo("optional-owned-01234567890123456789", text...)
		v = next()
		if x < 0 {
			alias(v, v+next())
		} else {
			copy = next()
			alias(v, copy, more()...)
		}
		fmt.Fprint(&out, text[0], "|", text[1], "|", calls)
		return out.String()
	})
}
