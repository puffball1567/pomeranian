package cppfrontendtest

import (
	"fmt"
	"testing"
)

func TestCPPFrontendConstructorLeavesNativeEffects(t *testing.T) {
	const source = `import cpp {Reset,Next,Calls} from "output";
class A{x:uint64;y:uint64;constructor(n:int64){
 if(Next()==uint64(1)&&n<0){const first=Next();this.x=first;this.x+=Next();const second=this.x+Next();this.y=second;this.y+=Next();}
 else if(Next()==uint64(2)&&n==0){let local=Next();local+=Next();this.y=local;this.x=this.y+Next();Next();}
 else{if(Next()==uint64(3)){let rows=[Next(),Next()];rows[0]+=Next();this.x=rows[0];this.y=this.x+rows[1];}else{this.x=Next();this.y=this.x+Next();}}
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
			first := next()
			x = first
			x += next()
			second := x + next()
			y = second
			y += next()
		} else if next() == 2 && n == 0 {
			local := next()
			local += next()
			y = local
			x = y + next()
			next()
		} else if next() == 3 {
			rows := [2]uint64{next(), next()}
			rows[0] += next()
			x = rows[0]
			y = x + rows[1]
		} else {
			x = next()
			y = x + next()
		}
		return fmt.Sprintf("%d|%d|%d", x, y, calls)
	})
}
