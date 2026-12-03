package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const restMethodsEffects = `
import cpp {Reset,Next,Calls,Traceuint64} from "output";
class Recorder{
 base:uint64;
 Log(v:uint64=Next(),copy:uint64=v+this.base,...values:Array<uint64>):uint64{Traceuint64(this.base);Traceuint64(v);Traceuint64(copy);for(const n of values){Traceuint64(n);}return uint64(len(values));}
 Collect<T>(head:T,...values:Array<T>):Array<T>{Traceuint64(this.base);Traceuint64(uint64(len(values)));return [head,...values];}
 static Text<T=string>(prefix:Array<T>=[],...values:Array<T>):Array<T>{Traceuint64(uint64(len(prefix)));Traceuint64(uint64(len(values)));return concat(prefix,values);}
 static get missing():(v:uint64)=>void{Next();return null;}
}
function More():Array<uint64>{const a=Next();const b=Next();return [a,b];}
function Make():Recorder{return new Recorder(Next());}
function Evaluate(x:int64):string{
 Reset();const receiver=new Recorder(Next());receiver.Log();receiver.Log(Next(),Next(),Next(),...More(),Next());
 Make().Log(Next(),Next(),...More());Recorder.Text();
 Recorder.Text<string>(["owned-prefix-01234567890123456789"],"owned-middle-01234567890123456789",...["owned-tail-01234567890123456789"]);
 receiver.Collect("owned-head-01234567890123456789","owned-next-01234567890123456789",...["owned-last-01234567890123456789"]);
 Recorder.missing?.(Next());
 if(x<0){receiver.Log(Next());}else{receiver.Log(Next(),Next(),...More());}
 return "|"+formatInteger(Calls());
}
function result():int64{return 0;}`

func testRestMethodEffects(t *testing.T) {
	var bindings []outBinding
	for _, b := range outResultBindings() {
		if b.Name == "Reset" || b.Name == "Next" || b.Name == "Calls" {
			bindings = append(bindings, b)
		}
	}
	for _, b := range optionalKnownBindings() {
		if b.Name == "Traceuint64" {
			bindings = append(bindings, b)
		}
	}
	checkMutableNativeOutput(t, restMethodsEffects, bindings, "testdata/out_result.c", "testdata/out_result.cpp", func(x int64) string {
		var out strings.Builder
		var calls uint64
		next := func() uint64 { calls++; return calls }
		trace := func(v ...uint64) {
			for _, n := range v {
				fmt.Fprint(&out, n, " ")
			}
		}
		log := func(base, v, copy uint64, values ...uint64) { trace(base, v, copy); trace(values...) }
		more := func() []uint64 { a, b := next(), next(); return []uint64{a, b} }
		base := next()
		v := next()
		log(base, v, v+base)
		v, copy, first := next(), next(), next()
		values := append([]uint64{first}, more()...)
		values = append(values, next())
		log(base, v, copy, values...)
		created := next()
		v, copy = next(), next()
		values = more()
		log(created, v, copy, values...)
		text := func(prefix []string, values ...string) []string {
			trace(uint64(len(prefix)), uint64(len(values)))
			return append(append([]string{}, prefix...), values...)
		}
		text(nil)
		text([]string{"owned-prefix-01234567890123456789"}, "owned-middle-01234567890123456789", "owned-tail-01234567890123456789")
		collect := func(head string, values ...string) []string {
			trace(base, uint64(len(values)))
			return append([]string{head}, values...)
		}
		collect("owned-head-01234567890123456789", "owned-next-01234567890123456789", "owned-last-01234567890123456789")
		next() // Getter executes; its null result suppresses the argument.
		if x < 0 {
			v = next()
			log(base, v, v+base)
		} else {
			v, copy = next(), next()
			log(base, v, copy, more()...)
		}
		fmt.Fprint(&out, "|", calls)
		return out.String()
	})
}
