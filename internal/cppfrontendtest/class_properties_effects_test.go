package cppfrontendtest

import (
	"fmt"
	"testing"
)

func TestCPPFrontendClassPropertiesNativeEffects(t *testing.T) {
	const source = `import cpp {Reset,Next,Calls} from "output";
class A{
 before:uint64=Next();
 constructor(public first:uint64,readonly second:uint64=Next()){first+=100;this.before+=Next();this.first+=Next();}
}
function Evaluate(x:int64):string{
 Reset();const a=new A(Next());const b=new A(Next(),Next());
 const c=x<0?new A(Next()):new A(uint64(7),uint64(9));
 return formatInteger(a.first)+"|"+formatInteger(a.second)+"|"+formatInteger(a.before)+"|"+formatInteger(b.first)+"|"+formatInteger(b.second)+"|"+formatInteger(b.before)+"|"+formatInteger(c.first)+"|"+formatInteger(c.second)+"|"+formatInteger(c.before)+"|"+formatInteger(Calls());
}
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
		type pair struct{ first, second, before uint64 }
		makePair := func(first, second uint64) pair {
			before := next()
			p := pair{first, second, before}
			first += 100
			p.before += next()
			p.first += next()
			return p
		}
		a := makePair(next(), next())
		b := makePair(next(), next())
		var c pair
		if x < 0 {
			c = makePair(next(), next())
		} else {
			c = makePair(7, 9)
		}
		return fmt.Sprintf("%d|%d|%d|%d|%d|%d|%d|%d|%d|%d", a.first, a.second, a.before, b.first, b.second, b.before, c.first, c.second, c.before, calls)
	})
}
