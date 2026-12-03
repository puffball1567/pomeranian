package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

func testSequenceEffects(t *testing.T) {
	source := `import cpp {Reset,Next,Calls,Traceuint64} from "output";
function Fixed():[2]uint64{Traceuint64(uint64(100));const a=Next();const b=Next();return [a,b];}
function Words():Array<string>{Traceuint64(uint64(200));return ["owned-012345678901234567890-"+formatInteger(Next()),"tail\0\xff"];}
function Text():string{Traceuint64(uint64(300));Next();return "A\0\xffZ";}
function Index(x:int64):int64{Traceuint64(uint64(400));Next();return x%7-3;}
function Make():Map<string,uint64>{Traceuint64(uint64(500));return new Map<string,uint64>().set("k",Next());}
class Stats{get length():int64{Traceuint64(uint64(600));return int64(Next());}}
function Handler(v:uint64):void{Traceuint64(uint64(700));Traceuint64(v);}
function length(this:Array<string>):int64{return 99;}
function size(this:Map<string,uint64>):int64{return 77;}
function Evaluate(x:int64):string{Reset();const fixed=Fixed().at(Index(x));Traceuint64(fixed.ok?uint64(1):uint64(0));Traceuint64(fixed.value);Traceuint64(uint64(Fixed().length));
const words=Words();const item=words.at(Index(x));Traceuint64(item.ok?uint64(1):uint64(0));const count=Words().length;Traceuint64(uint64(count));Traceuint64(uint64(words.length()));
const byte=Text().at(Index(x));Traceuint64(byte.ok?uint64(1):uint64(0));Traceuint64(uint64(byte.value));
const raw=Text().read(Index(x));Traceuint64(raw.ok?uint64(1):uint64(0));Traceuint64(uint64(raw.value));Traceuint64(uint64(Text().length));
const mapSize=Make().size;Traceuint64(uint64(mapSize));Traceuint64(uint64(new Stats().length));const record={length:4,size:5};Traceuint64(uint64(record.length+record.size));
const handlers:Array<(v:uint64)=>void>=[Handler,null];const fn=handlers.at(x%3).value;fn?.(Next());
const rows:Array<Array<string>>=[words];const saved=rows.at(-1).value;const updated=saved.write(0,"changed").value;
return item.value+"~"+saved.at(0).value+"~"+updated.at(0).value+"~"+formatInteger(Calls());}function result():int64{return 0;}`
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
	checkMutableNativeFiles(t, map[string]string{"main.kirsrc": source}, bindings, "testdata/out_result.c", "testdata/out_result.cpp", func(x int64) string {
		var out strings.Builder
		var calls uint64
		next := func() uint64 { calls++; return calls }
		trace := func(v ...uint64) {
			for _, n := range v {
				fmt.Fprint(&out, n, " ")
			}
		}
		fixed := func() []uint64 { trace(100); a, b := next(), next(); return []uint64{a, b} }
		words := func() []string {
			trace(200)
			return []string{fmt.Sprint("owned-012345678901234567890-", next()), "tail\x00\xff"}
		}
		text := func() string { trace(300); next(); return "A\x00\xffZ" }
		index := func() int64 { trace(400); next(); return x%7 - 3 }
		p := func(i int64, n int, relative bool) int {
			return sequenceReferencePosition("int64", uint64(i), n, relative)
		}
		values := fixed()
		at := p(index(), len(values), true)
		if at >= 0 {
			trace(1, values[at])
		} else {
			trace(0, 0)
		}
		trace(uint64(len(fixed())))
		original := words()
		at = p(index(), len(original), true)
		item := ""
		if at >= 0 {
			trace(1)
			item = original[at]
		} else {
			trace(0)
		}
		trace(uint64(len(words())))
		trace(99)
		for _, relative := range []bool{true, false} {
			s := text()
			at = p(index(), len(s), relative)
			if at >= 0 {
				trace(1, uint64(s[at]))
			} else {
				trace(0, 0)
			}
		}
		trace(uint64(len(text())))
		trace(500)
		next()
		trace(1)
		trace(600)
		trace(next())
		trace(9)
		if p(x%3, 2, true) == 0 {
			arg := next()
			trace(700, arg)
		}
		saved := append([]string{}, original...)
		updated := append([]string{}, saved...)
		updated[0] = "changed"
		fmt.Fprint(&out, item, "~", saved[0], "~", updated[0], "~", calls)
		return out.String()
	})
}
