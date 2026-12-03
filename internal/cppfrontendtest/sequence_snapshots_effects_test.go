package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

func testSequenceSnapshotEffects(t *testing.T) {
	files := map[string]string{
		"core.kirsrc": `import cpp {Next,Traceuint64} from "output";function entries(this:Array<string>):Array<{index:int64,value:string}>{Traceuint64(uint64(700));return [{index:9,value:"custom-"+formatInteger(Next())}];}export function Custom():string{const xs:Array<string>=["ignored"];let text="";for(const entry of xs.entries()){text=entry.value;}return text;}`,
		"main.kirsrc": `import {Custom} from "./core.kirsrc";import cpp {Reset,Next,Calls,Traceuint64} from "output";
function Words():Array<string>{Traceuint64(uint64(100));return ["owned-012345678901234567890-"+formatInteger(Next()),"tail\0\xff"];}
function Text():string{Traceuint64(uint64(200));Next();return "A\0\xffZ";}
function Handler(v:uint64):void{Traceuint64(uint64(300));Traceuint64(v);}
class Item{name:string;}
function Evaluate(x:int64):string{Reset();const original=Words();const keys=original.keys();const values=original.values();const entries=original.entries();const changed=original.write(0,"changed").value;
for(const k of keys){Traceuint64(uint64(k));}for(const [i,v] of Words().entries()){Traceuint64(uint64(i));Traceuint64(uint64(v.length));}
for(const {index,value} of Words().entries()){Traceuint64(uint64(index));Traceuint64(uint64(value.length));}
const text=Text();for(const e of text.entries()){Traceuint64(uint64(e.index));Traceuint64(uint64(e.value));}for(const b of Text().values()){Traceuint64(uint64(b));}
const handlers:Array<(v:uint64)=>void>=[Handler,null];const savedHandlers=handlers.values();savedHandlers.at(x%3).value?.(Next());
const rows:Array<Array<string>>=[original];const saved=rows.values().at(0).value;const updated=rows.entries().at(0).value.value.write(0,"nested").value;
const items:[1]Item=[new Item("class-"+formatInteger(Next()))];const classes=items.values();let copied=classes.at(0).value;copied.name="modified";
return values.at(0).value+"|"+entries.at(0).value.value+"|"+changed.at(0).value+"|"+saved.at(0).value+"|"+updated.at(0).value+"|"+classes.at(0).value.name+"|"+copied.name+"|"+Custom()+"|"+formatInteger(Calls());}
function result():int64{return 0;}`}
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
	checkMutableNativeFiles(t, files, bindings, "testdata/out_result.c", "testdata/out_result.cpp", func(x int64) string {
		var out strings.Builder
		var calls uint64
		next := func() uint64 { calls++; return calls }
		trace := func(v ...uint64) {
			for _, n := range v {
				fmt.Fprint(&out, n, " ")
			}
		}
		words := func() []string {
			trace(100)
			return []string{fmt.Sprint("owned-012345678901234567890-", next()), "tail\x00\xff"}
		}
		original := words()
		values := append([]string{}, original...)
		entries := append([]string{}, original...)
		changed := append([]string{}, original...)
		changed[0] = "changed"
		trace(0, 1)
		for loop := 0; loop < 2; loop++ {
			for i, v := range words() {
				trace(uint64(i), uint64(len(v)))
			}
		}
		text := func() string { trace(200); next(); return "A\x00\xffZ" }
		for i, b := range []byte(text()) {
			trace(uint64(i), uint64(b))
		}
		for _, b := range []byte(text()) {
			trace(uint64(b))
		}
		if sequenceReferencePosition("int64", uint64(x%3), 2, true) == 0 {
			arg := next()
			trace(300, arg)
		}
		saved := append([]string{}, original...)
		updated := append([]string{}, original...)
		updated[0] = "nested"
		className := fmt.Sprint("class-", next())
		trace(700)
		custom := fmt.Sprint("custom-", next())
		fmt.Fprint(&out, values[0], "|", entries[0], "|", changed[0], "|", saved[0], "|", updated[0], "|", className, "|modified|", custom, "|", calls)
		return out.String()
	})
}
