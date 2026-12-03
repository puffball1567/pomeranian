package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const capturedOptionalEffects = `
import cpp {Reset,Next,Calls,Traceuint64,Tracestring} from "output";
class Recorder{
 value:uint64;
 read(v:uint64=Next(),copy:uint64=v+this.value):void{Traceuint64(this.value);Traceuint64(v);Traceuint64(copy);}
 static get missing():(v:uint64)=>void{Next();return null;}
}
function Evaluate(x:int64):string{
 Reset();const base=Next();
 const f=(v:uint64=Next(),copy:uint64=v+base):void=>{Traceuint64(base);Traceuint64(v);Traceuint64(copy);};
 f?.();const alias=f;alias?.(Next());
 const relay=(v:uint64=Next()):void=>{alias?.(v);};relay?.();
 ((v:uint64=Next(),copy:uint64=v+base):void=>{Traceuint64(base);Traceuint64(v);Traceuint64(copy);})?.();
 let original=new Recorder(Next());const bound=original.read;original.value=999;
 bound?.();const again=bound;again?.(Next(),Next());
 const prefix="owned-capture-012345678901234567890123456789-"+formatInteger(base);
 const owned=(v:uint64=Next()):Array<string>=>{Traceuint64(v);return [prefix+formatInteger(v)];};owned?.();
 const text=(v:string=prefix+formatInteger(Next())):void=>{Tracestring(v);};text?.();
 Recorder.missing?.(Next());
 if(x<0){f?.(Next(),Next());}else{again?.(Next());}
 return "|"+formatInteger(Calls());
}
function result():int64{return 0;}`

func testCapturedOptionalEffects(t *testing.T) {
	var bindings []outBinding
	for _, b := range outResultBindings() {
		if b.Name == "Reset" || b.Name == "Next" || b.Name == "Calls" {
			bindings = append(bindings, b)
		}
	}
	for _, b := range optionalKnownBindings() {
		if b.Name == "Traceuint64" || b.Name == "Tracestring" {
			bindings = append(bindings, b)
		}
	}
	checkMutableNativeOutput(t, capturedOptionalEffects, bindings, "testdata/out_result.c", "testdata/out_result.cpp", func(x int64) string {
		var output strings.Builder
		var calls uint64
		next := func() uint64 { calls++; return calls }
		trace := func(values ...uint64) {
			for _, v := range values {
				fmt.Fprint(&output, v, " ")
			}
		}
		base := next()
		f := func(v, copy uint64) { trace(base, v, copy) }
		defaulted := func(v uint64) { f(v, v+base) }
		defaulted(next())
		alias := defaulted
		alias(next())
		relay := func() { alias(next()) }
		relay()
		defaulted(next())
		receiver := next()
		bound := func(v, copy uint64) { trace(receiver, v, copy) }
		v := next()
		bound(v, v+receiver)
		a, b := next(), next()
		bound(a, b)
		prefix := "owned-capture-012345678901234567890123456789-" + fmt.Sprint(base)
		owned := func(v uint64) []string { trace(v); return []string{prefix + fmt.Sprint(v)} }
		owned(next())
		fmt.Fprint(&output, collectionToken(prefix+fmt.Sprint(next())).token, " ")
		next() // Getter executes; its null result suppresses the argument.
		if x < 0 {
			a, b = next(), next()
			f(a, b)
		} else {
			v = next()
			bound(v, v+receiver)
		}
		fmt.Fprint(&output, "|", calls)
		return output.String()
	})
}
