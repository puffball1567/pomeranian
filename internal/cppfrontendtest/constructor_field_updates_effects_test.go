package cppfrontendtest

import (
	"fmt"
	"testing"
)

func TestCPPFrontendConstructorFieldUpdatesNativeEffects(t *testing.T) {
	const source = `import cpp {Reset,Next,Calls} from "output";
class A{base:uint64=1;rows:[2]uint64=[2,3];x:uint64;y:uint64;constructor(n:int64){
 if(Next()%uint64(2)==uint64(1)&&n<0){
  this.base=Next();this.x=this.base+Next();this.rows[int64(Next()%uint64(2))]+=Next();this.y=this.rows[1]+Next();
 }else{
  this.y=Next();this.x=this.y+Next();if(n%2==0){this.rows[1]+=Next();}this.base+=this.x;
 }
 this.base+=Next();
}}
function Evaluate(x:int64):string{Reset();const a=new A(x);return formatInteger(a.base)+"|"+formatInteger(a.x)+"|"+formatInteger(a.y)+"|"+formatInteger(a.rows[0])+"|"+formatInteger(a.rows[1])+"|"+formatInteger(Calls());}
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
		base, rows := uint64(1), [2]uint64{2, 3}
		var x, y uint64
		if next()%2 == 1 && n < 0 {
			base = next()
			x = base + next()
			index := int(next() % 2)
			rows[index] += next()
			y = rows[1] + next()
		} else {
			y = next()
			x = y + next()
			if n%2 == 0 {
				rows[1] += next()
			}
			base += x
		}
		base += next()
		return fmt.Sprintf("%d|%d|%d|%d|%d|%d", base, x, y, rows[0], rows[1], calls)
	})
}
