package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const deferredGenericEffectsSource = `import cpp {Record,Next} from "output";` + deferredGenericHelpers + `
class DGStamp{text:string;pair:[2]string;}
function DGText(n:int64):string{Record(n);return formatInteger(n)+"\0🐱owned-012345678901234567890";}
function DGLate<T>(token:T,text:string=DGText(7)):void{Record(15);Record(len(text));}
function DGMeta<T,U>(value:T):void{Record(16);}
function DGCopy<T>(value:T):T{return value;}
function DGInteger<T extends integer>(head:T):void{Record(head==head?1:0);}
function DGSigned<T extends signedInteger>(head:T):void{Record(head==head?1:0);}
function DGUnsigned<T extends unsignedInteger>(head:T):void{Record(head==head?1:0);}
function DGRaise(n:int64):void{if(n<0){throw n;}Record(91);}
function DGEffects(n:int64):int64{
 let pair:[2]string=["first","second"];let row:{text:string,pair:[2]string}={text:"original",pair:pair};let stamp=new DGStamp("original",pair);const copied=DGCopy(stamp);
 defer DGPair(pair,row);defer DGDefault(stamp);defer DGMeta<string,boolean>("meta");defer DGLate(DGText(1));
 pair[0]="changed";row.text="changed";stamp.text="changed";Record(len(copied.text));Record(len(copied.pair[0]));
 {defer DGCheck(DGText(Next(2)));Record(92);}
 for(let i=0;i<3;i+=1){defer DGOnly(DGText(i+10));if(i==1){continue;}Record(i+1000);}
 try{defer DGCheck(DGText(20));DGRaise(n);Record(93);}catch(e){Record(e);}
 defer DGInteger(int8(n));defer DGSigned(int16(n));defer DGUnsigned(uint32(n));
 return Next(n);
}
function result():int64{return DGEffects(1);}`

func handwrittenDeferredGenericEffects(n int64) string {
	var out strings.Builder
	record := func(n int64) { fmt.Fprintf(&out, "%d;", uint64(n)) }
	text := func(n int64) string { record(n); return fmt.Sprint(n) + "\x00🐱owned-012345678901234567890" }
	next := func(n int64) int64 { record(n + 100); return n + 1 }
	check := func(s string) { record(12); record(1); record(0) }
	only := func(s string) { record(10); record(1) }
	result := int64(0)
	func() {
		defer record(13)
		defer record(14)
		defer record(16)
		text(1)
		defer func() { s := text(7); record(15); record(int64(len(s))) }()
		record(int64(len("original")))
		record(int64(len("first")))
		func() { defer check(text(next(2))); record(92) }()
		for i := int64(0); i < 3; i++ {
			func() {
				defer only(text(i + 10))
				if i == 1 {
					return
				}
				record(i + 1000)
			}()
		}
		raised := func() bool {
			defer check(text(20))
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
		defer record(1)
		defer record(1)
		defer record(1)
		result = next(n)
	}()
	fmt.Fprintf(&out, "%d|\n", result)
	return out.String()
}

func testDeferredGenericEffects(t *testing.T) {
	m, cpp := deferredNative(t, deferredGenericEffectsSource)
	var target string
	for _, f := range m.Functions {
		if f.Name == "DGEffects" {
			target = f.Symbol
		}
	}
	harness := fmt.Sprintf("\nint main(){std::int64_t n;while(std::cin>>n){auto value=%s(n);std::cout<<value<<\"|\\n\";}}\n", target)
	var input, want strings.Builder
	for _, n := range []int64{-17, -1, 0, 1, 17} {
		fmt.Fprintln(&input, n)
		want.WriteString(handwrittenDeferredGenericEffects(n))
	}
	checkMapNativeModes(t, append(deferredFullTraceCPP(cpp), []byte(harness)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
