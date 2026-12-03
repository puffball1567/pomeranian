package cppfrontendtest

import (
	"fmt"
	"testing"
)

func TestCPPFrontendConstructorControlNativeEffects(t *testing.T) {
	const source = `import cpp {Reset,Next,Calls} from "output";
class A{x:uint64;y:uint64;constructor(n:int64){
 if(n<0){
  let seed=Next();let i=0;while(i<3){i++;if(i==2){continue;}seed+=Next();}
  this.x=seed;
  if(Next()==uint64(4)&&n<-1){const first=Next();if(Next()==uint64(6)){this.y=first+Next();}else{this.y=Next();}}
  else{const first=Next();{const second=Next();this.y=first+second;}}
  if(n%2==0){this.y+=Next();}else{Next();}
 }else{
  const seed=Next();
  if(Next()==uint64(2)&&n==0){const first=Next();this.x=seed+first;this.y=this.x+Next();}
  else{this.y=Next();this.x=this.y+seed;}
 }
 if(n==0){return;}
 this.x+=Next();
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
		if n < 0 {
			seed := next()
			for i := 1; i <= 3; i++ {
				if i == 2 {
					continue
				}
				seed += next()
			}
			x = seed
			if next() == 4 && n < -1 {
				first := next()
				if next() == 6 {
					y = first + next()
				} else {
					y = next()
				}
			} else {
				first, second := next(), next()
				y = first + second
			}
			if n%2 == 0 {
				y += next()
			} else {
				next()
			}
		} else {
			seed := next()
			if next() == 2 && n == 0 {
				first := next()
				x = seed + first
				y = x + next()
			} else {
				y = next()
				x = y + seed
			}
		}
		if n != 0 {
			x += next()
		}
		return fmt.Sprintf("%d|%d|%d", x, y, calls)
	})
}
