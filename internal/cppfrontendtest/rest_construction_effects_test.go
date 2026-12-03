package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const restConstructionEffects = `
import cpp {Reset,Next,Calls,Traceuint64} from "output";
class Build{
 stamp:uint64=Next();data:Array<uint64>;
 constructor(head:uint64=Next(),copy:uint64=head,...values:Array<uint64>){
  if(head%uint64(2)==uint64(0)){const n=copy+this.stamp;this.data=[n,...values];}
  else{this.data=[copy,...values];}
  Traceuint64(this.stamp);Traceuint64(head);for(const n of this.data){Traceuint64(n);}
 }
}
class Text{data:Array<string>;constructor(...values:Array<string>){this.data=values;Traceuint64(uint64(len(this.data)));}}
function Log(this:uint64,v:uint64=Next(),copy:uint64=v+this,...values:Array<uint64>):void{Traceuint64(this);Traceuint64(v);Traceuint64(copy);for(const n of values){Traceuint64(n);}}
function More():Array<uint64>{const a=Next();const b=Next();return [a,b];}
function Evaluate(x:int64):string{
 Reset();new Build();const first=new Build(Next(),Next(),Next(),...More(),Next());
 Next().Log();Next().Log(Next(),Next(),Next(),...More());
 const receiver=Next();const invoke=():void=>receiver.Log(Next(),Next(),...More());invoke();
 new Text("owned-first-01234567890123456789",...["owned-second-01234567890123456789"]);new Text();
 if(x<0){new Build(Next());}else{new Build(Next(),Next(),...More());}
 for(const n of first.data){Traceuint64(n);}return "|"+formatInteger(Calls());
}
function result():int64{return 0;}`

func testRestConstructionEffects(t *testing.T) {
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
	checkMutableNativeOutput(t, restConstructionEffects, bindings, "testdata/out_result.c", "testdata/out_result.cpp", func(x int64) string {
		var out strings.Builder
		var calls uint64
		next := func() uint64 { calls++; return calls }
		trace := func(values ...uint64) {
			for _, n := range values {
				fmt.Fprint(&out, n, " ")
			}
		}
		more := func() []uint64 { a, b := next(), next(); return []uint64{a, b} }
		build := func(head, copy uint64, values ...uint64) []uint64 {
			stamp := next()
			if head%2 == 0 {
				copy += stamp
			}
			data := append([]uint64{copy}, values...)
			trace(stamp, head)
			trace(data...)
			return data
		}
		log := func(receiver, v, copy uint64, values ...uint64) { trace(receiver, v, copy); trace(values...) }
		head := next()
		build(head, head)
		head, copy, v := next(), next(), next()
		values := append([]uint64{v}, more()...)
		values = append(values, next())
		first := build(head, copy, values...)
		receiver := next()
		v = next()
		log(receiver, v, v+receiver)
		receiver, v, copy = next(), next(), next()
		values = append([]uint64{next()}, more()...)
		log(receiver, v, copy, values...)
		receiver = next()
		invoke := func() { v, copy := next(), next(); log(receiver, v, copy, more()...) }
		invoke()
		text := func(values ...string) []string { trace(uint64(len(values))); return append([]string{}, values...) }
		text("owned-first-01234567890123456789", "owned-second-01234567890123456789")
		text()
		if x < 0 {
			head = next()
			build(head, head)
		} else {
			head, copy = next(), next()
			build(head, copy, more()...)
		}
		trace(first...)
		fmt.Fprint(&out, "|", calls)
		return out.String()
	})
}
