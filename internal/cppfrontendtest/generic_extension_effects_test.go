package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const genericExtensionEffects = `
import cpp {Reset,Next,Calls,Traceuint64} from "output";
function Out(v:uint64):void{Traceuint64(v);}
function Log<T extends comparable>(this:T,output:(v:T)=>void,v:T=this,copy:T=v):void{output(this);output(v);output(copy);}
function Rest<T extends comparable>(this:Array<T>,output:(v:T)=>void,...values:Array<T>):Array<T>{for(const v of this){output(v);}for(const v of values){output(v);}return concat(this,values);}
function First<T extends comparable>(this:Array<T>,v:T=arrayRead(this,0).value):T{return v;}
function Record<T extends integer>(this:{head:T,tail:T},v:T=this.head):T{return v;}
function Make():Array<uint64>{const a=Next();const b=Next();return [a,b];}
function MakeRecord():{head:uint64,tail:uint64}{const head=Next();const tail=Next();return {head,tail};}
function Evaluate(x:int64):string{
 Reset();let original=Next();const method=original.Log;const alias=method;original=Next();alias(Out);alias?.(Out,Next());
 Make().Rest(Out,Next(),...Make(),Next());
 let array=Make();const first=array.First;array=arrayWrite(array,0,Next()).value;first?.();Out(first());
 let record=MakeRecord();Out(record.Record());const read=record.Record;record.head=Next();Out(read());
 Out(MakeRecord().Record(Next()));
 if(x<0){Next().Log(Out);}else{Next().Log(Out,Next(),Next());}
 return "|"+formatInteger(Calls());
}
function result():int64{return 0;}`

func testGenericExtensionEffects(t *testing.T) {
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
	checkMutableNativeOutput(t, genericExtensionEffects, bindings, "testdata/out_result.c", "testdata/out_result.cpp", func(x int64) string {
		var out strings.Builder
		var calls uint64
		next := func() uint64 { calls++; return calls }
		trace := func(values ...uint64) {
			for _, v := range values {
				fmt.Fprint(&out, v, " ")
			}
		}
		log := func(receiver, v, copy uint64) { trace(receiver, v, copy) }
		original := next()
		snapshot := original
		method := func(v, copy uint64) { log(snapshot, v, copy) }
		alias := method
		original = next()
		alias(snapshot, snapshot)
		v := next()
		alias(v, v)
		makeArray := func() []uint64 { a, b := next(), next(); return []uint64{a, b} }
		receiver := makeArray()
		v = next()
		values := append([]uint64{v}, makeArray()...)
		values = append(values, next())
		trace(receiver...)
		trace(values...)
		array := makeArray()
		savedArray := append([]uint64{}, array...)
		first := func() uint64 { return savedArray[0] }
		array[0] = next()
		first()
		trace(first())
		type record struct{ head, tail uint64 }
		makeRecord := func() record { head, tail := next(), next(); return record{head, tail} }
		r := makeRecord()
		trace(r.head)
		savedRecord := r
		read := func() uint64 { return savedRecord.head }
		r.head = next()
		trace(read())
		makeRecord()
		trace(next())
		receiverValue := next()
		if x < 0 {
			log(receiverValue, receiverValue, receiverValue)
		} else {
			v, copy := next(), next()
			log(receiverValue, v, copy)
		}
		fmt.Fprint(&out, "|", calls)
		return out.String()
	})
}
