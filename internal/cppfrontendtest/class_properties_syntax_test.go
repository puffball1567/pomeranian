package cppfrontendtest

import "testing"

var classPropertiesSyntaxCases = []struct {
	name, source string
	oracle       func(int64) int64
}{
	{"public modifiers and contextual names", `class A {
 public readonly base:int64=4
 public public:int64=3
 public readonly:int64=2
 public get total():int64{return this.base+this.public+this.readonly}
 public Read():int64{return this.total}
 public static Make():A{return new A()}
}
class B{public():int64{return 7}}
function Evaluate(x:int64):int64{return A.Make().Read()+new B().public()+x%31}
function result():int64{return Evaluate(5)}`, func(x int64) int64 { return 16 + x%31 }},
	{"narrow defaults and contextual parameters", `type Byte=uint8
class Small {
 constructor(public value:Byte,readonly next:Byte=value+1,public flag:boolean=true,public:int64=7,readonly:int64=3,){value++;this.value+=2;assert(public+readonly==10)}
}
function Evaluate(x:int64):int64{const v=new Small(Byte(x));return int64(v.value)+int64(v.next)+(v.flag?5:0)}
function result():int64{return Evaluate(5)}`, func(x int64) int64 {
		value := uint8(x)
		return int64(value+2) + int64(value+1) + 5
	}},
	{"overloads share properties with transparent types", `type N=int64;type S=string;
class A{
 constructor(readonly value:N,public text:S="tail"){this.text+="first";}
 constructor(gate:boolean,readonly value:int64,public text:string="second"){if(gate){this.text+="yes";}else{this.text+="no";}}
}
type Alias=A;
function Evaluate(x:int64):int64{const n=x%31;const a=new A(n);const b=new Alias(n<0,n);return a.value+b.value+len(a.text)+len(b.text);}
function result():int64{return Evaluate(5);}`, func(x int64) int64 {
		n := x % 31
		text := "secondno"
		if n < 0 {
			text = "secondyes"
		}
		return 2*n + int64(len("tailfirst")+len(text))
	}},
	{"properties before field declarations and body early return", `class Pair{
 constructor(public first:int64,readonly second:int64=first+1){if(first<0){return;}this.other+=first;}
 public other:int64=7
 public Total():int64{return this.first+this.second+this.other}
}
function Evaluate(x:int64):int64{return new Pair(x%31).Total()}
function result():int64{return Evaluate(5)}`, func(x int64) int64 {
		n := x % 31
		other := int64(7)
		if n >= 0 {
			other += n
		}
		return n + n + 1 + other
	}},
	{"ordinary overload initializes the shared property", `class A{
 constructor(public value:int64){}
 constructor(gate:boolean){this.value=gate?8:3;}
}
function Evaluate(x:int64):int64{return new A(x%31).value+new A(x<0).value;}
function result():int64{return Evaluate(5);}`, func(x int64) int64 {
		value := int64(3)
		if x < 0 {
			value = 8
		}
		return x%31 + value
	}},
	{"nested comma defaults and callback signatures", `class Handler{
 constructor(public info:{left:int64,right:int64}={left:3,right:4},readonly rows:[2]string=["left","right"],readonly call:(v:int64)=>int64=(v:int64):int64=>{return v+2;}){this.info.right+=2;}
 public Read(n:int64):int64{return this.info.left+this.info.right+len(this.rows[0])+len(this.rows[1])+this.call(n);}
}
function Evaluate(x:int64):int64{return new Handler().Read(x%31);}
function result():int64{return Evaluate(5);}`, func(x int64) int64 { return 20 + x%31 }},
}

func TestCPPFrontendClassPropertiesSyntaxDifferential(t *testing.T) {
	for _, tc := range classPropertiesSyntaxCases {
		t.Run(tc.name, func(t *testing.T) {
			checkScalarLoopDifferential(t, tc.source, tc.oracle)
		})
	}
}
