package cppfrontendtest

import (
	"fmt"
	"testing"
)

func TestCPPFrontendClassStaticNativeEffects(t *testing.T) {
	const source = `import cpp {Reset,Next,Calls} from "output";
class Ops{
 unused:uint64=Next();
 static Add(a:uint64,b:uint64=Next()):uint64{return a+b;}
 static Add(a:uint64,gate:boolean):uint64{return gate?a+Next():a;}
 static Text(a:string,b:string="tail"):string{return a+b;}
 static Pair():[2]uint64{return [Next(),Next()];}
 static Mark(v:uint64):void{Next();}
}
function Evaluate(x:int64):string{Reset();const first=Ops.Add(Next());const second=Ops.Add(Next(),Next());const third=Ops.Add(Next(),false);const pair=Ops.Pair();const selected=x<0?Ops.Add(Next(),true):uint64(0);const active=x>=0&&Ops.Add(Next(),true)>uint64(0);Ops.Mark(Next());return formatInteger(first)+"|"+formatInteger(second)+"|"+formatInteger(third)+"|"+formatInteger(pair[0])+"|"+formatInteger(pair[1])+"|"+formatInteger(selected)+"|"+(active?"yes":"no")+"|"+Ops.Text("head")+"|"+formatInteger(Calls());}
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
		second := next()
		second += next()
		third := next()
		pair := [2]uint64{next(), next()}
		selected := uint64(0)
		active := "no"
		if x < 0 {
			selected = next()
			selected += next()
		} else {
			left := next()
			if left+next() > 0 {
				active = "yes"
			}
		}
		next()
		next()
		return fmt.Sprintf("%d|%d|%d|%d|%d|%d|%s|headtail|%d", first, second, third, pair[0], pair[1], selected, active, calls)
	})
}
