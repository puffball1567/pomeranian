package cppfrontendtest

import (
	"fmt"
	"testing"
)

func TestCPPFrontendClassStaticGettersNativeEffects(t *testing.T) {
	const source = `import cpp {Reset,Next,Calls} from "output";
type F=(v:uint64)=>uint64;function Plus(v:uint64):uint64{return v+3;}
class A{
 static get value():uint64{return Next();}
 static get action():F{Next();return Plus;}
 static get missing():F{Next();return null;}
 static Default(v:uint64=A.value):uint64{return v;}
 static get rows():[2]uint64{return [Next(),Next()];}
}
type Alias=A;
function Evaluate(x:int64):string{
 Reset();const first=A.value;const second=Alias["value"];const saved=A.action;
 const called=A.action(Next());A.missing?.(Next());
 const selected:F=A.missing??Alias.action;const coalesced=selected(Next());
 const defaulted=A.Default();const explicit=A.Default(Next());
 const lazy=x<0?A.value:uint64(0);const active=x>=0&&A.value>uint64(0);
 const rows=A.rows;
 return formatInteger(first)+"|"+formatInteger(second)+"|"+formatInteger(saved(1))+"|"+formatInteger(called)+"|"+formatInteger(coalesced)+"|"+formatInteger(defaulted)+"|"+formatInteger(explicit)+"|"+formatInteger(lazy)+"|"+(active?"yes":"no")+"|"+formatInteger(rows[0])+"|"+formatInteger(rows[1])+"|"+formatInteger(Calls());
}function result():int64{return len(Evaluate(5));}`
	var bindings []outBinding
	for _, b := range outResultBindings() {
		if b.Name == "Reset" || b.Name == "Next" || b.Name == "Calls" {
			bindings = append(bindings, b)
		}
	}
	checkMutableNativeOutput(t, source, bindings, "testdata/out_result.c", "testdata/out_result.cpp", func(x int64) string {
		var count uint64
		next := func() uint64 { count++; return count }
		first, second := next(), next()
		next() // Save the accessor's returned function, without re-reading it.
		next() // Read the callee before its argument.
		called := next() + 3
		next() // Null optional callee skips its argument.
		next() // Null coalescing's left accessor.
		next() // Reach the fallback accessor.
		coalesced := next() + 3
		defaulted, explicit := next(), next()
		var lazy uint64
		active := "no"
		if x < 0 {
			lazy = next()
		} else if next() > 0 {
			active = "yes"
		}
		a, b := next(), next()
		return fmt.Sprintf("%d|%d|%d|%d|%d|%d|%d|%d|%s|%d|%d|%d", first, second, 4, called, coalesced, defaulted, explicit, lazy, active, a, b, count)
	})
}
