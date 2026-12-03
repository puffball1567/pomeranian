package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

func testCheckedValueMethodEffects(t *testing.T) {
	files := map[string]string{
		"core.kirsrc": `import cpp {Next,Traceuint64} from "output";function get(this:Map<string,uint64>,v:uint64):uint64{Traceuint64(uint64(700));return v+Next();}export function Custom():uint64{return new Map<string,uint64>().get(Next());}`,
		"main.kirsrc": `import {Custom} from "./core.kirsrc";import cpp {Reset,Next,Calls,Traceuint64} from "output";
function Build():Array<uint64>{Traceuint64(uint64(100));const a=Next();const b=Next();return [a,b];}
function Make():Map<string,uint64>{Traceuint64(uint64(200));return new Map<string,uint64>().set("a",Next());}
function Key():string{Traceuint64(uint64(300));Next();return "k";}
function Value():uint64{Traceuint64(uint64(400));return Next();}
function Word():string{Traceuint64(uint64(500));return "owned-012345678901234567890123456789-"+formatInteger(Next())+"\0\xff";}
function Right():Map<string,uint64>{Traceuint64(uint64(600));return new Map<string,uint64>().set("a",Next());}
function Callback(v:uint64):void{Traceuint64(uint64(900));Traceuint64(v);}
function Evaluate(x:int64):string{Reset();const xs=Build().append(Next());const changed=xs.write(uint64(x),Next());Traceuint64(changed.ok?uint64(1):uint64(0));for(const v of changed.value){Traceuint64(v);}Traceuint64(xs.read(0).value);
const popped=xs.pop();Traceuint64(popped.value);for(const v of popped.rest){Traceuint64(v);}const removed=xs.removeAt(uint64(x));Traceuint64(removed.ok?uint64(1):uint64(0));Traceuint64(removed.value);Traceuint64(uint64(len(removed.rest)));for(const v of removed.rest){Traceuint64(v);}
const table=Make().set(Key(),Value());const entries=table.entries();const deleted=table.delete(Key());const merged=table.merge(Right());Traceuint64(table.get("a").value);Traceuint64(merged.get("a").value);Traceuint64(deleted.has("k")?uint64(1):uint64(0));Traceuint64(entries.find((e:{key:string,value:uint64}):boolean=>e.key=="k").value.value);
const words:Array<string>=[Word(),Word()];let nested=new Map<string,Array<string>>().set("row",words);const saved=nested.values();const replacement=nested.get("row").value.write(0,"changed").value;nested=nested.set("row",replacement);
const handlers=new Map<string,(v:uint64)=>void>().set("cb",Callback).set("none",null);const fn=handlers.get("cb").value;fn?.(Next());handlers.get("none").value?.(Next());handlers.get("absent").value?.(Next());Traceuint64(Custom());
return saved.read(0).value.read(0).value+"|"+nested.get("row").value.read(0).value+"|"+formatInteger(Calls());}function result():int64{return 0;}`,
	}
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
		trace(100)
		a, b := next(), next()
		xs := []collectionValue{collectionToken(a), collectionToken(b), collectionToken(next())}
		written := handwrittenGenericCopy(xs)
		value := next()
		index := extractPosition("uint64", uint64(x), len(xs))
		if index >= 0 {
			written[index] = collectionToken(value)
			trace(1)
		} else {
			trace(0)
		}
		for _, v := range written {
			trace(v.value.(uint64))
		}
		trace(a)
		_, v, rest := extractReference(xs, len(xs)-1, collectionToken(uint64(0)))
		trace(v.value.(uint64))
		for _, n := range rest {
			trace(n.value.(uint64))
		}
		ok, v, rest := extractReference(xs, index, collectionToken(uint64(0)))
		if ok {
			trace(1)
		} else {
			trace(0)
		}
		trace(v.value.(uint64), uint64(len(rest)))
		for _, n := range rest {
			trace(n.value.(uint64))
		}
		trace(200)
		left := next()
		trace(300)
		next()
		trace(400)
		item := next()
		table := map[string]uint64{"a": left, "k": item}
		snapshot := map[string]uint64{}
		for k, v := range table {
			snapshot[k] = v
		}
		trace(300)
		next()
		deleted := map[string]uint64{"a": left}
		trace(600)
		right := next()
		trace(table["a"], right)
		if _, exists := deleted["k"]; exists {
			trace(1)
		} else {
			trace(0)
		}
		trace(snapshot["k"])
		word := func() string {
			trace(500)
			return fmt.Sprint("owned-012345678901234567890123456789-", next(), "\x00\xff")
		}
		words := []string{word(), word()}
		saved := append([]string{}, words...)
		replacement := append([]string{}, words...)
		replacement[0] = "changed"
		argument := next()
		trace(900, argument)
		argument = next()
		trace(700)
		trace(argument + next())
		fmt.Fprint(&out, saved[0], "|", replacement[0], "|", calls)
		return out.String()
	})
}
