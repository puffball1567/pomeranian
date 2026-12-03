package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

func testSavedRestMethodEffects(t *testing.T) {
	files := map[string]string{
		"core.kirsrc": `import cpp {Next,Traceuint64} from "output";function Seed():uint64{return Next();}export function Log(this:uint64,v:uint64=Seed(),copy:uint64=v+Seed(),...xs:Array<uint64>):Array<uint64>{Traceuint64(this);Traceuint64(v);Traceuint64(copy);for(const n of xs){Traceuint64(n);}return [v,copy,...xs];}export function Echo<T extends comparable=string>(this:uint64,head:T,...xs:Array<T>):Array<T>{Traceuint64(this);Traceuint64(uint64(len(xs)));return [head,...xs];}`,
		"api.kirsrc":  `export {Log as Write,Echo} from "./core.kirsrc";`,
		"main.kirsrc": `import {Write,Echo} from "./api.kirsrc";import cpp {Reset,Next,Calls,Traceuint64} from "output";
function More():Array<uint64>{const a=Next();const b=Next();return [a,b];}
class Recorder{base:uint64;Log(v:uint64=Next(),...xs:Array<uint64>):void{Traceuint64(this.base);Traceuint64(v);for(const n of xs){Traceuint64(n);}}}
function Evaluate(x:int64):string{Reset();let n=Next();const f=n.Write;const alias=f;n=Next();alias?.();(alias)(Next(),Next(),Next(),...More(),Next());
const nested=():void=>{const g=alias;g?.(Next(),Next(),...More());};nested();
let recorder=new Recorder(Next());const saved=recorder.Log;recorder.base=Next();saved?.();saved(Next(),...More());
const echo=Next().Echo;const text=echo("owned-012345678901234567890123456789\0\xff","tail");echo?.("optional-owned-01234567890123456789",...text);
if(x<0){alias(Next());}else{alias?.(Next(),Next(),...More());}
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
		n := next()
		snapshot := n
		log := func(v, copy uint64, xs ...uint64) { trace(snapshot, v, copy); trace(xs...) }
		alias := log
		n = next()
		v := next()
		alias(v, v+next())
		v, copy, first := next(), next(), next()
		xs := append([]uint64{first}, more()...)
		xs = append(xs, next())
		alias(v, copy, xs...)
		nested := func() { g := alias; v, copy := next(), next(); g(v, copy, more()...) }
		nested()
		base := next()
		saved := func(v uint64, xs ...uint64) { trace(base, v); trace(xs...) }
		next()
		saved(next())
		v = next()
		saved(v, more()...)
		receiver := next()
		word := "owned-012345678901234567890123456789\x00\xff"
		echo := func(head string, xs ...string) []string {
			trace(receiver, uint64(len(xs)))
			return append([]string{head}, xs...)
		}
		text := echo(word, "tail")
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
