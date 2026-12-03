package cppfrontendtest

import (
	"fmt"
	"testing"
)

func TestCPPFrontendClassInitializationNativeEffects(t *testing.T) {
	const source = `import cpp {Reset,Next,Calls} from "output";
class A{x:uint64;y:uint64;constructor(n:int64){
 if(Next()==uint64(1)&&n<0){this.y=Next();this.x=Next();}
 else if(Next()==uint64(2)&&n==0){this.x=Next();this.y=Next();}
 else{if(Next()==uint64(3)){this.y=Next();this.x=Next();}else{this.x=Next();this.y=Next();}}
}}
function Evaluate(x:int64):string{Reset();const a=new A(x);return formatInteger(a.x)+"|"+formatInteger(a.y)+"|"+formatInteger(Calls());}
function result():int64{return len(Evaluate(5));}`
	var bindings []outBinding
	for _, binding := range outResultBindings() {
		if binding.Name == "Reset" || binding.Name == "Next" || binding.Name == "Calls" {
			bindings = append(bindings, binding)
		}
	}
	checkMutableNativeOutput(t, source, bindings, "testdata/out_result.c", "testdata/out_result.cpp", func(n int64) string {
		var calls, x, y uint64
		next := func() uint64 { calls++; return calls }
		if next() == 1 && n < 0 {
			y = next()
			x = next()
		} else if next() == 2 && n == 0 {
			x = next()
			y = next()
		} else if next() == 3 {
			y = next()
			x = next()
		} else {
			x = next()
			y = next()
		}
		return fmt.Sprintf("%d|%d|%d", x, y, calls)
	})
}
