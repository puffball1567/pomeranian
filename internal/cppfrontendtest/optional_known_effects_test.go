package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const optionalKnownEffects = `
import cpp {Reset,Next,Calls,Traceuint64} from "output";
function Emit(v:uint64,copy:uint64=Next()):void{Traceuint64(v);Traceuint64(copy);}
function Emit(v:boolean,copy:uint64=Next()):void{Traceuint64(v?uint64(100):uint64(200));Traceuint64(copy);}
class Events{
 static Run(v:uint64,copy:uint64=Next()):void{Traceuint64(v);Traceuint64(copy);}
 static Run(v:boolean,copy:uint64=Next()):void{Traceuint64(v?uint64(100):uint64(200));Traceuint64(copy);}
 static get action():(v:uint64,copy:uint64)=>void{Next();return Emit;}
 static get missing():(v:uint64,copy:uint64)=>void{Next();return null;}
 static Owned(v:uint64=Next()):Array<string>{Traceuint64(v);return ["long-owned-012345678901234567890123456789-"+formatInteger(v)];}
 static Take(p:Box<int64>=box(int64(Next()))):void{Traceuint64(uint64(boxRead(p)));}
}
function Evaluate(x:int64):string{
 type Local=Events;Reset();
 Emit?.(Next());Emit?.(x<0);Local.Run?.(Next(),Next());Local["Run"]?.(true);
 const selected:(v:uint64,copy:uint64)=>void=Local.Run;selected?.(Next());
 const alias=selected;alias?.(Next(),Next());
 const arrow=(v:uint64=Next()):void=>{Traceuint64(v);};arrow?.();
 const missing:(v:uint64,copy:uint64)=>void=null;missing?.(Next(),Next());
 Local.missing?.(Next(),Next());Local.action?.(Next(),Next());
 const saved=Local.action;saved?.(Next(),Next());
 Local.Owned?.();Local.Take?.();
 {const Emit:(v:uint64,copy:uint64)=>void=null;Emit?.(Next(),Next());}
 if(x<0){Emit?.(false);}else{Local.Run?.(Next());}
 return "|"+formatInteger(Calls());
}
function result():int64{return 0;}
`

func testOptionalKnownEffects(t *testing.T) {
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
	checkMutableNativeOutput(t, optionalKnownEffects, bindings, "testdata/out_result.c", "testdata/out_result.cpp", func(x int64) string {
		var output strings.Builder
		var count uint64
		next := func() uint64 { count++; return count }
		trace := func(v uint64) { fmt.Fprint(&output, v, " ") }
		emit := func(v, copy uint64) { trace(v); trace(copy) }
		defaulted := func(v uint64) { copy := next(); emit(v, copy) }
		defaulted(next())
		if x < 0 {
			defaulted(100)
		} else {
			defaulted(200)
		}
		first, second := next(), next()
		emit(first, second)
		defaulted(100)
		defaulted(next())
		first, second = next(), next()
		emit(first, second)
		trace(next())
		var missing func(uint64, uint64)
		if missing != nil {
			missing(next(), next())
		}
		next() // Null getter: its arguments stay dormant.
		next() // Non-null getter precedes both arguments.
		first, second = next(), next()
		emit(first, second)
		next() // Save one getter result; the later call does not read it again.
		first, second = next(), next()
		emit(first, second)
		trace(next())
		owner := next()
		trace(owner)
		if x < 0 {
			defaulted(200)
		} else {
			defaulted(next())
		}
		fmt.Fprint(&output, "|", count)
		return output.String()
	})
}
