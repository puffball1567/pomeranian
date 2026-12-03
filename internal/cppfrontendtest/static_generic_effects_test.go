package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const staticGenericEffects = `
import cpp {Reset,Next,Calls,Traceuint64} from "output";
class Events{
 static Emit<T>(v:T,copy:T=v,ticket:uint64=Next()):Array<T>{Traceuint64(ticket);return [v,copy];}
 static Count<Z extends integer=uint16>(v:uint64=Next(),copy:uint64=v+1):void{Traceuint64(v);Traceuint64(copy);}
 static Text<T=string>(xs:Array<T>=[]):Array<T>{Traceuint64(uint64(len(xs)));return xs;}
 static Relay<Z extends integer,T extends comparable>(value:T):void{
  const saved=value;
  const f=(v:T=saved,ticket:uint64=Next()):void=>{Events.Emit<T>?.(v,v,ticket);};f?.();const alias=f;alias?.(saved);
  ((v:T=saved):void=>{Events.Emit?.(v);})?.();
 }
 static get missing():(v:uint64)=>void{Next();return null;}
}
function Evaluate(x:int64):string{
 type Local=Events;Reset();Local.Emit?.(Next());Local["Emit"]<uint64>?.(Next(),Next(),Next());
 const selected=Local.Emit<uint64>;selected?.(Next());const alias=selected;alias?.(Next(),Next());
 Local.Count?.();Local.Count<uint32>(Next(),Next());Local.Text?.();Local.Text<int64>([1,2]);
 const prefix="static-generic-owned-01234567890123456789-"+formatInteger(Next());
 Local.Emit<string>?.(prefix);Local.Relay<int16,string>(prefix);Local.missing?.(Next());
 if(x<0){Local.Count?.();}else{alias?.(Next());}
 return "|"+formatInteger(Calls());
}
function result():int64{return 0;}`

func testStaticGenericEffects(t *testing.T) {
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
	checkMutableNativeOutput(t, staticGenericEffects, bindings, "testdata/out_result.c", "testdata/out_result.cpp", func(x int64) string {
		var out strings.Builder
		var calls uint64
		next := func() uint64 { calls++; return calls }
		trace := func(v ...uint64) {
			for _, x := range v {
				fmt.Fprint(&out, x, " ")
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
		text := func(xs []int64) []int64 { trace(uint64(len(xs))); return xs }
		text(nil)
		text([]int64{1, 2})
		prefix := "static-generic-owned-01234567890123456789-" + fmt.Sprint(next())
		owned := func(v, copy string, ticket uint64) []string { trace(ticket); return []string{v, copy} }
		owned(prefix, prefix, next())
		relay := func(saved string) {
			f := func(v string, ticket uint64) { owned(v, v, ticket) }
			f(saved, next())
			alias := f
			alias(saved, next())
			owned(saved, saved, next())
		}
		relay(prefix)
		next() // The null getter suppresses its argument.
		if x < 0 {
			v = next()
			count(v, v+1)
		} else {
			v = next()
			alias(v, v, next())
		}
		fmt.Fprint(&out, "|", calls)
		return out.String()
	})
}
