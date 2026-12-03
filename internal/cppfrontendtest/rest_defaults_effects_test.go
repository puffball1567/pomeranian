package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const restDefaultsEffectsSource = `
function Mark(n:int64):int64{return n;}
function Trace():uint64{return 0;}
function Reset():void{}
function RDPair():Array<int64>{return [Mark(4),Mark(5)];}
function RDEmpty():Array<int64>{Mark(6);return [];}
function RDPick(a:int64=Mark(2),b:int64=Mark(a+1),...values:Array<int64>):int64{Mark(8);let total=a*100+b*10;for(const [i,value] of values.entries()){total+=value*(i+1);}return total;}
function RDOrder(mode:int64):uint64{Reset();let score=0;if(mode==0){score=RDPick();}else if(mode==1){score=RDPick(Mark(4));}else if(mode==2){score=RDPick(Mark(4),Mark(5));}else{score=RDPick(Mark(1),Mark(2),Mark(3),...RDPair(),...RDEmpty());}return Trace()*1000+uint64(score);}
function RDDefault():int64{return Mark(7);}
function RDLexical(x:int64=RDDefault(),...values:Array<int64>):int64{return x+len(values);}
function RDLexicalCheck():uint64{Reset();const RDDefault=99;const score=RDLexical();return Trace()*1000+uint64(score)+uint64(RDDefault);}
function RDTwice(n:int64):int64{return n*2;}
function RDCallback(f:(value:int64)=>int64=RDTwice,n:int64=3,...values:Array<int64>):int64{return f(n)+len(values);}
function RDRecord({a,b}:{a:int64,b:int64}={a:2,b:3},...values:Array<int64>):int64{return a*10+b+len(values);}
function RDRec(n:int64=2,base:int64=n+1,...values:Array<int64>):int64{if(n<=0){return base+len(values);}return RDRec(n-1,base+1,...values);}
function RDWords(xs:Array<string> = ["a\0🐱","owned-012345678901234567890"],count:int64=len(xs),...values:Array<string>):int64{xs=append(xs,"tail");return len(xs)*100+count*10+len(values);}
function RDBorrow(owner:Box<int64> = box(3),...values:Array<int64>):int64{return boxRead(owner)+len(values);}
function RDConsume(owner:Box<int64> = box(5),...values:Array<int64>):int64{const taken=owner;return boxRead(taken)+len(values);}
function RDVoids(n:int64=Mark(2),...values:Array<string>):void{Mark(8);len(values);}
function RDVoidCheck(flag:boolean):uint64{Reset();const run=():void=>RDVoids();run();flag&&RDVoids();return Trace();}
function RDCompose(n:int64):int64{let owner=box(n);const borrowed=RDBorrow(owner);const kept=boxRead(owner);const used=RDConsume(owner);return borrowed+kept+used+RDBorrow()+RDConsume()+RDCallback()+RDCallback(RDTwice,n,1,2)+RDRecord()+RDRecord({a:n,b:4},1)+RDRec()+RDRec(0)+RDRec(2,10,1,2)+RDWords()+RDWords(["one"],1,"extra")+int64(RDLexicalCheck());}
function result():int64{return RDCompose(7);}`

func restDefaultsComposeExpected(n int64) int64 {
	return n*3 + 3 + 5 + 6 + (n*2 + 2) + 23 + (n*10 + 4 + 1) + 5 + 1 + 14 + 320 + 211 + 7106
}

func testRestDefaultsEffects(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, restDefaultsEffectsSource)
	var harness, input, want strings.Builder
	harness.WriteString("\n#include <iostream>\nint main(){std::int64_t n;while(std::cin>>n){")
	for mode := 0; mode < 4; mode++ {
		fmt.Fprintf(&harness, "std::cout<<%s(%d)<<' ';", symbols["RDOrder"], mode)
	}
	fmt.Fprintf(&harness, "std::cout<<%s(n)<<' '<<%s(false)<<' '<<%s(true)<<'\\n';}}\n", symbols["RDCompose"], symbols["RDVoidCheck"], symbols["RDVoidCheck"])
	for n := int64(-5); n <= 5; n++ {
		fmt.Fprintln(&input, n)
		for mode := 0; mode < 4; mode++ {
			var trace uint64
			mark := func(n int64) int64 { trace = trace*10 + uint64(n); return n }
			var a, b int64
			var rest []int64
			switch mode {
			case 0:
				a = mark(2)
				b = mark(a + 1)
			case 1:
				a = mark(4)
				b = mark(a + 1)
			case 2:
				a, b = mark(4), mark(5)
			default:
				a, b = mark(1), mark(2)
				rest = []int64{mark(3), mark(4), mark(5)}
				mark(6)
			}
			mark(8)
			score := a*100 + b*10
			for i, v := range rest {
				score += v * int64(i+1)
			}
			fmt.Fprint(&want, trace*1000+uint64(score), " ")
		}
		fmt.Fprintln(&want, restDefaultsComposeExpected(n), 28, 2828)
	}
	checkMapNativeModes(t, append(cpp, []byte(harness.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
