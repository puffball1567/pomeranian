package cppfrontendtest

import (
	"fmt"
	"testing"
)

func testLocalClassAliasEffects(t *testing.T) {
	const source = `import cpp {Reset,Next,Calls} from "output";
function Plus(v:uint64):uint64{return v+3;}
class Events{
 static get value():uint64{return Next();}
 static get action():(v:uint64)=>uint64{Next();return Plus;}
 static get missing():(v:uint64)=>uint64{Next();return null;}
 static Default(v:uint64=Events.value):uint64{return v;}
 static Visit(v:uint64):void{Next();}
}
function Evaluate(x:int64):string{
 type Local=Events;type Again=Local;
 Reset();const a=Local.value;const b=Again["value"];
 const saved=Local.action;const called=Again.action(Next());
 Local.missing?.(Next());const fallback=Local.missing??Again.action;
 const chosen=fallback(Next());const first=Local.Default();const explicit=Again.Default(Next());
 Local.Visit(Next());Again["Visit"](Next());
 const lazy=x<0?Local.value:uint64(0);
 const reached=x>=0&&Again.value>uint64(0);
 const captured=():uint64=>Local.value;
 const last=captured();
 return formatInteger(a)+"|"+formatInteger(b)+"|"+formatInteger(saved(1))+"|"+formatInteger(called)+"|"+formatInteger(chosen)+"|"+formatInteger(first)+"|"+formatInteger(explicit)+"|"+formatInteger(lazy)+"|"+(reached?"yes":"no")+"|"+formatInteger(last)+"|"+formatInteger(Calls());
}function result():int64{return len(Evaluate(5));}`
	var bindings []outBinding
	for _, b := range outResultBindings() {
		if b.Name == "Reset" || b.Name == "Next" || b.Name == "Calls" {
			bindings = append(bindings, b)
		}
	}
	checkMutableNativeOutput(t, source, bindings, "testdata/out_result.c", "testdata/out_result.cpp", func(x int64) string {
		var calls uint64
		next := func() uint64 { calls++; return calls }
		a, b := next(), next()
		next()
		next()
		called := next() + 3
		next()
		next()
		next()
		chosen := next() + 3
		first, explicit := next(), next()
		next()
		next()
		next()
		next()
		var lazy uint64
		reached := "no"
		if x < 0 {
			lazy = next()
		} else if next() > 0 {
			reached = "yes"
		}
		last := next()
		return fmt.Sprintf("%d|%d|%d|%d|%d|%d|%d|%d|%s|%d|%d", a, b, 4, called, chosen, first, explicit, lazy, reached, last, calls)
	})
}
