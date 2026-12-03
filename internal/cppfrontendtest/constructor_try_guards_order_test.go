package cppfrontendtest

import (
	"fmt"
	"testing"
)

func TestCPPFrontendConstructorTryGuardsOrder(t *testing.T) {
	for _, inverted := range []bool{false, true} {
		t.Run(fmt.Sprint(inverted), func(t *testing.T) {
			const success = `const scoped=box(n);defer Finish(2);this.x=boxRead(scoped)+this.base;Step(3);`
			const failure = `Step(4);throw int64(n%uint64(97));`
			branch := `if(Decide(n)){` + success + `}else{` + failure + `}`
			if inverted {
				branch = `if(!Decide(n)){` + failure + `}else{` + success + `}`
			}
			source := `import cpp {Reset,Step,Trace,Calls} from "enums";function Finish(v:uint8):void{Step(v);}function Decide(n:uint64):boolean{Step(1);return n%uint64(3)!=0;}class A{base:uint64=5;x:uint64;constructor(n:uint64){defer Finish(9);try{` + branch + `Step(5);this.x+=1;}catch(e){Step(6);this.x=n+uint64(e);}Step(7);}}function Evaluate(n:uint64,unused:uint64):[4]uint64{Reset();const value=new A(n);return [value.base,value.x,Trace(),Calls()];}function result():int64{return 42;}`
			m := classStaticSetterModule(t, source, true)
			checkClassStaticSetterMatrix(t, m, func(n, _ uint64) []uint64 {
				value := n + 6
				trace, calls := uint64(132579), uint64(6)
				if n%3 == 0 {
					value = n + n%97
					trace, calls = 14679, 5
				}
				return []uint64{5, value, trace, calls}
			}, true)
		})
	}
}
