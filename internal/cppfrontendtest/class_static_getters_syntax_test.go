package cppfrontendtest

import "testing"

var classStaticGetterSyntaxCases = []struct {
	name, source string
	oracle       func(int64) int64
}{
	{"optional terminators and aliases", `type Alias=A
class A {
 public static get value():int64 { return 7 }
 static get empty():[0]string { return [] }
 static Read(v:int64=Alias.value):int64 { return v+Alias["value"] }
}
function Evaluate(x:int64):int64 { return Alias.Read()+A.value+x%31+len(A.empty) }
function result():int64 { return Evaluate(5) }`, func(x int64) int64 { return 21 + x%31 }},
	{"forward reads and chained calls", `class A{static get pair():B{return new B(C.value);}static get action():()=>int64{return Value;}}
class B{n:int64;get twice():int64{return this.n*2;}Read(v:int64):int64{return this.n+v;}}
class C{static get value():int64{return 9;}}
function Value():int64{return 11;}
function Evaluate(x:int64):int64{return A.pair.twice+A.pair.Read(x%31)+A.action();}function result():int64{return Evaluate(5);}`, func(x int64) int64 { return 38 + x%31 }},
	{"typed callbacks and narrow values", `type F=(v:uint8)=>uint8;function Plus(v:uint8):uint8{return v+1;}
class A{static get f():F{return Plus;}static get n():int8{return -128;}static get flags():[2]boolean{return [true,false];}}
function Evaluate(x:int64):int64{const a:[2]uint8=map([uint8(x),uint8(255)],A.f);return int64(a[0])+int64(a[1])+int64(A.n)+(A.flags[0]?1:2);}function result():int64{return Evaluate(5);}`, func(x int64) int64 { return int64(uint8(x)+1) - 127 }},
	{"constructor and receiver defaults", `class A{static get n():int64{return 4;}static get text():string{return "abc";}}
class B{constructor(public n:int64=A.n,readonly text:string=A.text){}Read(v:int64=A.n+this.n):int64{return v+len(this.text);}}
function Evaluate(x:int64):int64{const b=new B(x%31);return b.Read()+new B().Read()+len(A.text);}function result():int64{return Evaluate(5);}`, func(x int64) int64 { return x%31 + 21 }},
}

func TestCPPFrontendClassStaticGettersSyntax(t *testing.T) {
	for _, test := range classStaticGetterSyntaxCases {
		t.Run(test.name, func(t *testing.T) {
			checkScalarLoopDifferential(t, test.source, test.oracle)
		})
	}
}
