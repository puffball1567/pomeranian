package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const genericDefaultsEffectsSource = genericDefaultsHelpers + `
function Mark(n:int64):int64{return n;}
function Trace():uint64{return 0;}
function Reset():void{}
function GDInit<T>(head:T,n:int64=Mark(2),tail:T=GDValue<T>(head),...values:Array<T>):int64{Mark(8);return n+len(values)+(GDEqual<int64>(7)?1:0);}
function GDPair():Array<int64>{return [Mark(4),Mark(5)];}
function GDEffect(mode:int64):uint64{Reset();let score=0;if(mode==0){score=GDInit(Mark(1));}else if(mode==1){score=GDInit(Mark(1),Mark(3));}else{score=GDInit(Mark(1),Mark(2),Mark(3),...GDPair());}return Trace()*1000+uint64(score);}
function GDRec<T>(head:T,n:int64=2,tail:T=head,...values:Array<T>):Array<T>{if(n==0){return GDCollect(head,tail,...values);}return GDRec<T>(head,n-1,tail,...values);}
function GDIgnored<T>(head:T,tail:T=head):void{const saved=GDValue(head,tail);}
function GDDiscard():int64{const text="a\0🐱owned-012345678901234567890";const f=():void=>GDIgnored(text);f();true&&GDIgnored(text);const xs=GDRec(text);return len(xs)+len(arrayRead(xs,1).value)+GDCount<string>();}
function GDShapes():int64{const pair:[2]string=["first","second"];const row:{words:[2]string,code:int64}={words:pair,code:7};const saved=GDValue(row);const copied=GDValue(pair);const xs:Array<int64>=[1,2];const clone=GDValue(xs);const changed=arrayWrite(clone,0,9).value;return len(saved.words[1])+len(copied[0])+arrayRead(xs,0).value+arrayRead(changed,0).value+len(GDValue("owned",GDEmpty<string>().length==0?"different":"other"));}
function GDTwo<T,U>(head:T,tag:U,tail:T=head,again:U=tag):T{return tail;}
function GDMultiCheck():int64{return GDTwo<int64,boolean>(7,true)+GDTwo(8,"tag")+len(GDEmpty<string>())+len(GDRec<int64>(1,0))+int64(GDCount<uint8>(3,0,255));}
function result():int64{return GDDiscard();}`

func testGenericDefaultsEffects(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, genericDefaultsEffectsSource)
	var harness strings.Builder
	harness.WriteString("\n#include <iostream>\nint main(){")
	for mode := 0; mode < 3; mode++ {
		fmt.Fprintf(&harness, "std::cout<<%s(%d)<<' ';", symbols["GDEffect"], mode)
	}
	fmt.Fprintf(&harness, "std::cout<<%s()<<' '<<%s()<<' '<<%s()<<'\\n';}\n", symbols["GDDiscard"], symbols["GDShapes"], symbols["GDMultiCheck"])
	var want strings.Builder
	for mode := 0; mode < 3; mode++ {
		var trace uint64
		mark := func(n int64) int64 { trace = trace*10 + uint64(n); return n }
		mark(1)
		n := int64(0)
		if mode == 1 {
			n = mark(3)
		} else {
			n = mark(2)
		}
		var rest []int64
		if mode == 2 {
			mark(3)
			rest = []int64{mark(4), mark(5)}
		}
		mark(8)
		fmt.Fprint(&want, trace*1000+uint64(n+int64(len(rest))+1), " ")
	}
	fmt.Fprintln(&want, 2+len("a\x00🐱owned-012345678901234567890")+1, len("second")+len("first")+1+9+len("different"), 7+8+2+5)
	checkMapNativeModes(t, append(cpp, []byte(harness.String())...), "", want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
