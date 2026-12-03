package cppfrontendtest

import (
	"fmt"
	"testing"
)

func TestCPPFrontendConstructorSwitchesNativeEffects(t *testing.T) {
	const source = `import cpp {Reset,Next,Calls} from "output";
class A{base:uint64=7;rows:[2]uint64=[2,3];x:uint64;y:uint64;constructor(n:int64){
 switch(uint64(n&3)+Next()){
  case Next():{this.base=Next();this.x=this.base+Next();this.y=this.x+Next();}break;
  default:{this.base+=Next();}
  case Next():{this.x=Next();this.y=this.x+Next();this.rows[int64(Next()%uint64(2))]+=Next();}break;
  case Next():{this.x=Next();this.y=this.x+Next();}
 }
 this.base+=Next();
}}
function Evaluate(x:int64):string{Reset();const a=new A(x);return formatInteger(a.base)+"|"+formatInteger(a.x)+"|"+formatInteger(a.y)+"|"+formatInteger(a.rows[0])+"|"+formatInteger(a.rows[1])+"|"+formatInteger(Calls());}
function result():int64{return len(Evaluate(5));}`
	var bindings []outBinding
	for _, b := range outResultBindings() {
		if b.Name == "Reset" || b.Name == "Next" || b.Name == "Calls" {
			bindings = append(bindings, b)
		}
	}
	checkMutableNativeOutput(t, source, bindings, "testdata/out_result.c", "testdata/out_result.cpp", func(n int64) string {
		var calls uint64
		next := func() uint64 { calls++; return calls }
		base, rows := uint64(7), [2]uint64{2, 3}
		subject := uint64(n&3) + next()
		selected := 0
		if subject == next() {
			selected = 1
		} else if subject == next() {
			selected = 2
		} else if subject == next() {
			selected = 3
		}
		var x, y uint64
		switch selected {
		case 1:
			base = next()
			x = base + next()
			y = x + next()
		default:
			base += next()
			fallthrough
		case 2:
			x = next()
			y = x + next()
			index := int(next() % 2)
			rows[index] += next()
		case 3:
			x = next()
			y = x + next()
		}
		base += next()
		return fmt.Sprintf("%d|%d|%d|%d|%d|%d", base, x, y, rows[0], rows[1], calls)
	})
}
