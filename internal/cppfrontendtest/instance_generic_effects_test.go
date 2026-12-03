package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const instanceGenericEffects = `
import cpp {Reset,Next,Calls,Traceuint64} from "output";
class Recorder{
 value:uint64;
 Emit<T>(v:T,copy:T=v,ticket:uint64=Next()):Array<T>{Traceuint64(this.value);Traceuint64(ticket);return [v,copy];}
 Read<Z extends integer=uint16>(v:uint64=this.value,ticket:uint64=Next()):Array<uint64>{Traceuint64(this.value);Traceuint64(v);Traceuint64(ticket);Traceuint64(uint64(sizeOf<Z>()));return [v];}
 static get missing():(v:uint64)=>void{Next();return null;}
}
function MakeReceiver():Recorder{return new Recorder(Next());}
function Relay<T extends comparable>(receiver:Recorder,value:T):void{
 const saved=value;const method=receiver.Emit<T>;const nested=(v:T=saved):void=>{method?.(v);};nested?.();
}
function Evaluate(x:int64):string{
 Reset();let receiver=new Recorder(Next());receiver.Emit(Next());receiver["Emit"]<uint64>(Next(),Next(),Next());
 const method=receiver.Emit<uint64>;receiver.value=999;method?.(Next());const alias=method;alias?.(Next(),Next());
 const read=receiver.Read;receiver.value=7;read?.();
 MakeReceiver().Emit<string>("owned-receiver-01234567890123456789-"+formatInteger(Next()));
 Relay(receiver,"nested-owned-string-01234567890123456789");Recorder.missing?.(Next());
 if(x<0){alias?.(Next(),Next());}else{receiver.Emit<uint64>(Next());}
 return "|"+formatInteger(Calls());
}
function result():int64{return 0;}`

func testInstanceGenericEffects(t *testing.T) {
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
	checkMutableNativeOutput(t, instanceGenericEffects, bindings, "testdata/out_result.c", "testdata/out_result.cpp", func(x int64) string {
		var out strings.Builder
		var calls uint64
		next := func() uint64 { calls++; return calls }
		trace := func(v ...uint64) {
			for _, n := range v {
				fmt.Fprint(&out, n, " ")
			}
		}
		emit := func(receiver, v, copy, ticket uint64) []uint64 { trace(receiver, ticket); return []uint64{v, copy} }
		receiver := next()
		v := next()
		emit(receiver, v, v, next())
		v, copy, ticket := next(), next(), next()
		emit(receiver, v, copy, ticket)
		saved := receiver
		method := func(v, copy, ticket uint64) { emit(saved, v, copy, ticket) }
		receiver = 999
		v = next()
		method(v, v, next())
		alias := method
		v, copy = next(), next()
		alias(v, copy, next())
		readReceiver := receiver
		receiver = 7
		trace(readReceiver, readReceiver, next(), 2)
		created := next()
		text := "owned-receiver-01234567890123456789-" + fmt.Sprint(next())
		owned := func(receiver uint64, v, copy string, ticket uint64) []string {
			trace(receiver, ticket)
			return []string{v, copy}
		}
		owned(created, text, text, next())
		relay := func(receiver uint64, value string) {
			method := func(v string) { owned(receiver, v, v, next()) }
			nested := func(v string) { method(v) }
			nested(value)
		}
		relay(receiver, "nested-owned-string-01234567890123456789")
		next() // The null getter suppresses its argument.
		if x < 0 {
			v, copy = next(), next()
			alias(v, copy, next())
		} else {
			v = next()
			emit(receiver, v, v, next())
		}
		fmt.Fprint(&out, "|", calls)
		return out.String()
	})
}
