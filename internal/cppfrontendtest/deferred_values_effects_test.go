package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const deferredValuesEffectsSource = `import cpp {Record,Next} from "output";
class DVStamp{text:string;pair:[2]string;}
function DVText(n:int64):string{Record(n);return formatInteger(n)+"\0🐱owned-012345678901234567890";}
function DVObserve(text:string):void{Record(len(text));for(let i=0;i<len(text);i+=1){Record(int64(text[i]));}}
function DVDefault(text:string=DVText(8)):void{DVObserve(text);}
function DVFinish(words:Array<string>,rows:Array<{text:string,code:int64}>,stamp:DVStamp):void{
 Record(90);for(const word of words){DVObserve(word);}for(const row of rows){DVObserve(row.text);Record(row.code);}
 DVObserve(stamp.text);for(const word of stamp.pair){DVObserve(word);}
}
function DVRaise(n:int64):void{if(n<0){throw n;}Record(91);}
function DVEffects(n:int64):int64{
 let words:Array<string>=[DVText(1),DVText(2)];let rows:Array<{text:string,code:int64}>=[{text:DVText(3),code:7}];
 let stamp=new DVStamp(DVText(4),["first","second"]);
 defer DVDefault();defer DVFinish(words,rows,stamp);
 words=append(words,"later");rows=arrayWrite(rows,0,{text:"changed",code:99}).value;stamp.text="changed";
 {defer DVFinish([DVText(Next(5)),DVText(Next(6))],[],new DVStamp("temporary",["a","b"]));Record(92);}
 for(let i=0;i<3;i+=1){defer DVObserve(DVText(i+10));if(i==1){continue;}Record(i+1000);}
 try{defer DVObserve(DVText(20));DVRaise(n);Record(93);}catch(e){Record(e);}
 return Next(n);
}
function result():int64{return DVEffects(1);}`

func deferredFullTraceCPP(cpp []byte) []byte {
	cpp = []byte(strings.Replace(string(cpp), "#include <cstdint>", "#include <cstdint>\n#include <iostream>", 1))
	return []byte(strings.Replace(string(cpp), "++count;", "++count; std::cout << static_cast<std::uint64_t>(value) << ';';", 1))
}

func handwrittenDeferredValuesEffects(n int64) string {
	var out strings.Builder
	record := func(n int64) { fmt.Fprintf(&out, "%d;", uint64(n)) }
	text := func(n int64) string {
		record(n)
		return fmt.Sprint(n) + "\x00🐱owned-012345678901234567890"
	}
	observe := func(s string) { deferredWriteValue(&out, collectionToken(s)) }
	next := func(n int64) int64 { record(n + 100); return n + 1 }
	finish := func(words []string, row string, code int64, hasRow bool, stamp string, pair [2]string) {
		record(90)
		for _, s := range words {
			observe(s)
		}
		if hasRow {
			observe(row)
			record(code)
		}
		observe(stamp)
		for _, s := range pair {
			observe(s)
		}
	}
	result := int64(0)
	func() {
		words := []string{text(1), text(2)}
		row, stamp := text(3), text(4)
		defer func() { observe(text(8)) }()
		defer finish(append([]string(nil), words...), row, 7, true, stamp, [2]string{"first", "second"})
		func() {
			defer finish([]string{text(next(5)), text(next(6))}, "", 0, false, "temporary", [2]string{"a", "b"})
			record(92)
		}()
		for i := int64(0); i < 3; i++ {
			func() {
				defer observe(text(i + 10))
				if i == 1 {
					return
				}
				record(i + 1000)
			}()
		}
		raised := func() bool {
			defer observe(text(20))
			if n < 0 {
				return true
			}
			record(91)
			record(93)
			return false
		}()
		if raised {
			record(n)
		}
		result = next(n)
	}()
	fmt.Fprintf(&out, "%d|\n", result)
	return out.String()
}

func testDeferredValuesEffects(t *testing.T) {
	m, cpp := deferredNative(t, deferredValuesEffectsSource)
	var target string
	for _, f := range m.Functions {
		if f.Name == "DVEffects" {
			target = f.Symbol
		}
	}
	harness := fmt.Sprintf("\nint main(){std::int64_t n;while(std::cin>>n){auto value=%s(n);std::cout<<value<<\"|\\n\";}}\n", target)
	var input, want strings.Builder
	for _, n := range []int64{-17, -1, 0, 1, 17} {
		fmt.Fprintln(&input, n)
		want.WriteString(handwrittenDeferredValuesEffects(n))
	}
	checkMapNativeModes(t, append(deferredFullTraceCPP(cpp), []byte(harness)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
