package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const genericOptionalEffects = `
import cpp {Reset,Next,Calls,Traceuint64,Tracestring} from "output";
function Emit<T>(v:T,copy:T=v,ticket:uint64=Next()):Array<T>{Traceuint64(ticket);return [v,copy];}
function Count<Z extends integer=uint16>(v:uint64=Next(),copy:uint64=v+1):void{Traceuint64(v);Traceuint64(copy);}
function Empty<T=string>(xs:Array<T>=[]):Array<T>{Traceuint64(uint64(len(xs)));return xs;}
function Forward<Unused extends integer,T extends comparable>(value:T):void{
 const saved=value;
 const f=(v:T=saved,ticket:uint64=Next()):Array<T>=>{Traceuint64(ticket);return [saved,v];};
 f?.();const alias=f;alias?.(saved);alias?.(saved,Next());
 const relay=(ticket:uint64=Next()):void=>{alias?.(saved,ticket);};relay?.();
 ((v:T=saved,ticket:uint64=Next()):void=>{Traceuint64(ticket);})?.();
}
class Runtime{static get missing():(v:uint64)=>void{Next();return null;}}
function Evaluate(x:int64):string{
 Reset();Emit?.(Next());Emit<uint64>?.(Next(),Next(),Next());
 const selected:(v:uint64,copy:uint64,ticket:uint64)=>Array<uint64>=Emit;selected?.(Next());
 const alias=selected;alias?.(Next(),Next());
 Count?.();Count<uint32>?.(Next(),Next());
 Empty?.();Empty<int64>?.([1,2]);
 const prefix="generic-owning-string-01234567890123456789-"+formatInteger(Next());
 Emit?.(prefix);Forward<int16,string>(prefix);
 const text=(v:string=prefix+formatInteger(Next())):void=>{Tracestring(v);};text?.();
 Runtime.missing?.(Next());
 if(x<0){Count?.();}else{alias?.(Next());}
 return "|"+formatInteger(Calls());
}
function result():int64{return 0;}`

func testGenericOptionalEffects(t *testing.T) {
	var bindings []outBinding
	for _, b := range outResultBindings() {
		if b.Name == "Reset" || b.Name == "Next" || b.Name == "Calls" {
			bindings = append(bindings, b)
		}
	}
	for _, b := range optionalKnownBindings() {
		if b.Name == "Traceuint64" || b.Name == "Tracestring" {
			bindings = append(bindings, b)
		}
	}
	checkMutableNativeOutput(t, genericOptionalEffects, bindings, "testdata/out_result.c", "testdata/out_result.cpp", func(x int64) string {
		var output strings.Builder
		var calls uint64
		next := func() uint64 { calls++; return calls }
		trace := func(values ...uint64) {
			for _, v := range values {
				fmt.Fprint(&output, v, " ")
			}
		}
		emit := func(v, copy, ticket uint64) []uint64 { trace(ticket); return []uint64{v, copy} }
		v := next()
		emit(v, v, next())
		v, copy, ticket := next(), next(), next()
		emit(v, copy, ticket)
		selected := emit
		v = next()
		selected(v, v, next())
		alias := selected
		v, copy = next(), next()
		alias(v, copy, next())
		count := func(v, copy uint64) { trace(v, copy) }
		v = next()
		count(v, v+1)
		v, copy = next(), next()
		count(v, copy)
		empty := func(xs []int64) []int64 { trace(uint64(len(xs))); return xs }
		empty(nil)
		empty([]int64{1, 2})
		prefix := "generic-owning-string-01234567890123456789-" + fmt.Sprint(next())
		owned := func(v, copy string, ticket uint64) []string { trace(ticket); return []string{v, copy} }
		owned(prefix, prefix, next())
		forward := func(saved string) {
			f := func(v string, ticket uint64) []string { trace(ticket); return []string{saved, v} }
			f(saved, next())
			alias := f
			alias(saved, next())
			alias(saved, next())
			relay := func(ticket uint64) { alias(saved, ticket) }
			relay(next())
			trace(next())
		}
		forward(prefix)
		fmt.Fprint(&output, collectionToken(prefix+fmt.Sprint(next())).token, " ")
		next() // Getter runs, but its null result suppresses the argument.
		if x < 0 {
			v = next()
			count(v, v+1)
		} else {
			v = next()
			alias(v, v, next())
		}
		fmt.Fprint(&output, "|", calls)
		return output.String()
	})
}
