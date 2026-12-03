package cppfrontendtest

import (
	"fmt"
	"testing"
)

func TestCPPFrontendClassGettersNativeEffects(t *testing.T) {
	const source = `import cpp {Reset,Next,Calls} from "output";
function Plus(v:uint64):uint64{return v+3;}
class A{n:uint64;get value():uint64{return this.n+Next();}get action():(v:uint64)=>uint64{Next();return Plus;}}
function Make():A{return new A(Next());}
function Evaluate(x:int64):string{Reset();const first=Make().value;const action=Make().action;const invoked=Make().action(Next());const a=new A(uint64(x&3));const one=a.value;const two=a.value;const selected=x<0?a.value:uint64(0);const active=x>=0&&a.value>uint64(0);return formatInteger(first)+"|"+formatInteger(action(1))+"|"+formatInteger(invoked)+"|"+formatInteger(one)+"|"+formatInteger(two)+"|"+formatInteger(selected)+"|"+(active?"yes":"no")+"|"+formatInteger(Calls());}
function result():int64{return len(Evaluate(5));}`
	var bindings []outBinding
	for _, b := range outResultBindings() {
		if b.Name == "Reset" || b.Name == "Next" || b.Name == "Calls" {
			bindings = append(bindings, b)
		}
	}
	checkMutableNativeOutput(t, source, bindings, "testdata/out_result.c", "testdata/out_result.cpp", func(x int64) string {
		var calls uint64
		next := func() uint64 { calls++; return calls }
		first := next()
		first += next()
		next()
		next()
		next()
		next()
		invoked := next() + 3
		n := uint64(x & 3)
		one := n + next()
		two := n + next()
		selected := uint64(0)
		if x < 0 {
			selected = n + next()
		}
		active := "no"
		if x >= 0 && n+next() > 0 {
			active = "yes"
		}
		return fmt.Sprintf("%d|%d|%d|%d|%d|%d|%s|%d", first, 4, invoked, one, two, selected, active, calls)
	})
}
