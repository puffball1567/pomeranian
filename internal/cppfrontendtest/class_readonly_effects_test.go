package cppfrontendtest

import (
	"fmt"
	"testing"
)

func TestCPPFrontendClassReadonlyNativeEffects(t *testing.T) {
	const source = `import cpp {Reset,Next,Calls} from "output";
class A{readonly n:uint64;readonly rows:[2]uint64;value:uint64=3;get total():uint64{return this.n+this.rows[0]+this.rows[1]+this.value;}}
function Make():A{return new A(Next(),[Next(),Next()]);}
function Evaluate(x:int64):string{Reset();let a=Make();let rows=a.rows;rows[0]+=Next();a.value+=Next();const first=a.total;const nested=Make().rows[0];const selected=x<0?Make().n:uint64(0);const active=x>=0&&Make().n>uint64(0);return formatInteger(first)+"|"+formatInteger(rows[0])+"|"+formatInteger(a.rows[0])+"|"+formatInteger(nested)+"|"+formatInteger(selected)+"|"+(active?"yes":"no")+"|"+formatInteger(Calls());}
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
		n, r0, r1 := next(), next(), next()
		copy0 := r0 + next()
		value := uint64(3) + next()
		first := n + r0 + r1 + value
		next()
		nested := next()
		next()
		selected := uint64(0)
		active := "no"
		if x < 0 {
			selected = next()
			next()
			next()
		} else {
			if next() > 0 {
				active = "yes"
			}
			next()
			next()
		}
		return fmt.Sprintf("%d|%d|%d|%d|%d|%s|%d", first, copy0, r0, nested, selected, active, calls)
	})
}
