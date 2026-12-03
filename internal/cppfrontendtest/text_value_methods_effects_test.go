package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

func testTextValueEffects(t *testing.T) {
	source := `import cpp {Reset,Next,Calls,Traceuint64} from "output";
function Build():string{Traceuint64(uint64(100));return " \towned-012345678901234567890-"+formatInteger(Next())+": a\0\xff :tail \r\n";}
function Separator():string{Traceuint64(uint64(200));Next();return ":";}
function Limit(x:int64):int64{Traceuint64(uint64(300));Next();return x%5;}
function Word():string{Traceuint64(uint64(400));return "word-012345678901234567890-"+formatInteger(Next())+"\0\xff";}
function Evaluate(x:int64):string{Reset();const row=Build().trimAscii().splitN(Separator(),Limit(x));
const joined=row.join(Separator());const plain=row.join();const fixed:[3]string=[Word(),"",Word()];const combined=fixed.join(Separator());
return joined+"~"+plain+"~"+combined+"~"+row.join("|")+"~"+formatInteger(Calls());}function result():int64{return 0;}`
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
		trace := func(n uint64) { fmt.Fprint(&out, n, " ") }
		trace(100)
		text := fmt.Sprint(" \towned-012345678901234567890-", next(), ": a\x00\xff :tail \r\n")
		sep := func() string { trace(200); next(); return ":" }
		separator := sep()
		trace(300)
		next()
		row := handwrittenTextSplit(strings.Trim(text, " \t\r\n\v\f"), separator, x%5)
		joined := strings.Join(row, sep())
		plain := strings.Join(row, "")
		word := func() string { trace(400); return fmt.Sprint("word-012345678901234567890-", next(), "\x00\xff") }
		fixed := []string{word(), "", word()}
		combined := strings.Join(fixed, sep())
		fmt.Fprint(&out, joined, "~", plain, "~", combined, "~", strings.Join(row, "|"), "~", calls)
		return out.String()
	})
}
