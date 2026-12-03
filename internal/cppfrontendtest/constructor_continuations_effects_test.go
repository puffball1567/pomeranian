package cppfrontendtest

import (
	"fmt"
	"testing"
)

func TestCPPFrontendConstructorContinuationsNativeEffects(t *testing.T) {
	const source = `import cpp {Reset,Next,Calls} from "output";
class First{x:uint64;y:uint64;constructor(n:int64){
 if(Next()%uint64(2)==uint64(1)&&n<0){this.x=Next();this.y=Next();return;}
 else{const first=Next();this.y=first;this.x=this.y+Next();}
 this.y+=Next();
}}
class Second{x:uint64;y:uint64;constructor(n:int64){
 if(n<0&&Next()%uint64(2)==uint64(0)){this.x=Next();this.y=Next();}
 else{this.x=Next();this.y=Next();return;}
 this.y+=Next();
}}
function Evaluate(x:int64):string{Reset();const a=new First(x);const b=new Second(x);return formatInteger(a.x)+"|"+formatInteger(a.y)+"|"+formatInteger(b.x)+"|"+formatInteger(b.y)+"|"+formatInteger(Calls());}
function result():int64{return len(Evaluate(5));}`
	var bindings []outBinding
	for _, binding := range outResultBindings() {
		if binding.Name == "Reset" || binding.Name == "Next" || binding.Name == "Calls" {
			bindings = append(bindings, binding)
		}
	}
	checkMutableNativeOutput(t, source, bindings, "testdata/out_result.c", "testdata/out_result.cpp", func(n int64) string {
		var calls uint64
		next := func() uint64 { calls++; return calls }
		first := func() (uint64, uint64) {
			if next()%2 == 1 && n < 0 {
				x, y := next(), next()
				return x, y
			} else {
				seed := next()
				y, x := seed, seed+next()
				y += next()
				return x, y
			}
		}
		second := func() (uint64, uint64) {
			if n < 0 && next()%2 == 0 {
				x, y := next(), next()
				y += next()
				return x, y
			} else {
				x, y := next(), next()
				return x, y
			}
		}
		ax, ay := first()
		bx, by := second()
		return fmt.Sprintf("%d|%d|%d|%d|%d", ax, ay, bx, by, calls)
	})
}
