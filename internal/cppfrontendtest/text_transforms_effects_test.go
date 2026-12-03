package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

func testTextTransformEffects(t *testing.T) {
	source := `import cpp {Reset,Next,Calls,Traceuint64} from "output";
function Build():string{Traceuint64(uint64(100));return "PRE:"+formatInteger(Next())+":aZ-owned-012345678901234567890\0\xff:TAIL";}
function Separator(x:int64):string{Traceuint64(uint64(200));Next();return x%3==0?":":x%3==1?"":"missing";}
function Mark(x:int64):string{Traceuint64(uint64(300));Next();return x%2==0?"PRE:":"absent";}
function End(x:int64):string{Traceuint64(uint64(400));Next();return x%2==0?":TAIL":"absent";}
function Evaluate(x:int64):string{Reset();const first=Build().cut(Separator(x));const last=Build().cutLast(Separator(x));
const left=Build().stripPrefix(Mark(x)).toLowerAscii();const right=Build().stripSuffix(End(x)).toUpperAscii();
const values:Array<string>=[first.before,first.after,last.before,last.after,left,right];
const upper=x%2!=0;
return values.map((s:string):string=>upper?s.toUpperAscii():s.toLowerAscii()).join("~")+"~"+(first.found?"1":"0")+"~"+(last.found?"1":"0")+"~"+formatInteger(Calls());}
function result():int64{return 0;}`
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
		trace := func(v uint64) { fmt.Fprint(&out, v, " ") }
		build := func() string {
			trace(100)
			return fmt.Sprint("PRE:", next(), ":aZ-owned-012345678901234567890\x00\xff:TAIL")
		}
		sep := func() string {
			trace(200)
			next()
			if x%3 == 0 {
				return ":"
			}
			if x%3 == 1 {
				return ""
			}
			return "missing"
		}
		value := build()
		firstBefore, firstAfter, firstFound := strings.Cut(value, sep())
		value = build()
		separator := sep()
		lastBefore, lastAfter, lastFound := value, "", false
		if i := strings.LastIndex(value, separator); i >= 0 {
			lastBefore, lastAfter, lastFound = value[:i], value[i+len(separator):], true
		}
		value = build()
		trace(300)
		next()
		mark := "absent"
		if x%2 == 0 {
			mark = "PRE:"
		}
		left := handwrittenAsciiCase(strings.TrimPrefix(value, mark), false)
		value = build()
		trace(400)
		next()
		end := "absent"
		if x%2 == 0 {
			end = ":TAIL"
		}
		right := handwrittenAsciiCase(strings.TrimSuffix(value, end), true)
		values := []string{firstBefore, firstAfter, lastBefore, lastAfter, left, right}
		for i, s := range values {
			values[i] = handwrittenAsciiCase(s, x%2 != 0)
		}
		first, last := "0", "0"
		if firstFound {
			first = "1"
		}
		if lastFound {
			last = "1"
		}
		fmt.Fprint(&out, strings.Join(values, "~"), "~", first, "~", last, "~", calls)
		return out.String()
	})
}
