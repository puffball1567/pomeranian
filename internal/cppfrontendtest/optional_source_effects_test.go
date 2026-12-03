package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const optionalSourceEffects = `
import cpp {Reset,Next,Calls,Traceuint64} from "output";
function Out(v:uint64):void{Traceuint64(v);}
class Receiver{
 base:uint64;
 Log(v:uint64=Next(),copy:uint64=v+this.base,...values:Array<uint64>):Array<uint64>{Out(this.base);Out(v);Out(copy);for(const n of values){Out(n);}return [v,copy,...values];}
 Fixed(v:uint64=Next()):void{Out(this.base);Out(v);}
 get missing():(v:uint64)=>void{Next();return null;}
 get action():(v:uint64)=>void{Next();return Out;}
 static Words<T=string>(prefix:Array<T>=[],...values:Array<T>):Array<T>{Out(uint64(len(prefix)));Out(uint64(len(values)));return concat(prefix,values);}
}
type Slot={action:(v:uint64)=>void};
function Make():Receiver{return new Receiver(Next());}
function MakeSlot(missing:boolean):Slot{Next();return {action:missing?null:Out};}
function More():Array<uint64>{const a=Next();const b=Next();return [a,b];}
function Named(v:uint64,copy:uint64=v,...values:Array<uint64>):void{Out(v);Out(copy);for(const n of values){Out(n);}}
function Evaluate(x:int64):string{
 Reset();Make().Log?.();Make().Log?.(Next(),Next(),Next(),...More(),Next());
 Make().missing?.(Next());Make().action?.(Next());
 MakeSlot(true).action?.(Next());MakeSlot(false).action?.(Next());
 Named?.(Next(),Next(),...More());
 Receiver.Words?.();Receiver.Words<string>?.(["prefix-owned-01234567890123456789"],"middle-owned-01234567890123456789",...["last-owned-01234567890123456789"]);
 if(x<0){Make().Fixed?.();}else{Make().Log?.(Next(),Next(),...More());}
 return "|"+formatInteger(Calls());
}
function result():int64{return 0;}`

func testOptionalSourceEffects(t *testing.T) {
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
	checkMutableNativeOutput(t, optionalSourceEffects, bindings, "testdata/out_result.c", "testdata/out_result.cpp", func(x int64) string {
		var out strings.Builder
		var calls uint64
		next := func() uint64 { calls++; return calls }
		trace := func(values ...uint64) {
			for _, v := range values {
				fmt.Fprint(&out, v, " ")
			}
		}
		more := func() []uint64 { a, b := next(), next(); return []uint64{a, b} }
		log := func(base, v, copy uint64, values ...uint64) []uint64 {
			trace(base, v, copy)
			trace(values...)
			return append([]uint64{v, copy}, values...)
		}
		base := next()
		v := next()
		log(base, v, v+base)
		base, v, copy, first := next(), next(), next(), next()
		values := append([]uint64{first}, more()...)
		values = append(values, next())
		log(base, v, copy, values...)
		next()
		next() // Missing getter; the argument is suppressed.
		next()
		next()
		trace(next())
		next() // Missing function field; the argument is suppressed.
		next()
		trace(next())
		v, copy = next(), next()
		values = more()
		trace(v, copy)
		trace(values...)
		words := func(prefix []string, values ...string) []string {
			trace(uint64(len(prefix)), uint64(len(values)))
			return append(append([]string{}, prefix...), values...)
		}
		words(nil)
		words([]string{"prefix-owned-01234567890123456789"}, "middle-owned-01234567890123456789", "last-owned-01234567890123456789")
		base = next()
		if x < 0 {
			trace(base, next())
		} else {
			v, copy = next(), next()
			log(base, v, copy, more()...)
		}
		fmt.Fprint(&out, "|", calls)
		return out.String()
	})
}
