package cppfrontendtest

import (
	"testing"
)

const classConstructorsSource = `class Point {
 x:int64; y:int64;
 constructor(x:int64,y:int64=x+1){const adjusted=x+2;this.x=adjusted;this.y=y;this.x+=1;if(y<0){this.y-=2;}else{this.y+=2;}}
 Total(extra:int64=this.x):int64{return this.x+this.y+extra;}
}
class Text {
 text:string="0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef";
 rows:[2]string=["left","right"];
 constructor(tail:string="!"){this.text+=tail;this.rows[1]+=tail;for(let i=0;i<3;i++){this.text+=".";}if(len(tail)==0){return;}this.rows[0]=this.text;}
 Total():int64{return len(this.text)+len(this.rows[0])+len(this.rows[1]);}
}
class Bundle {p:Point;t:Text;constructor(n:int64){this.p=new Point(n);this.t=new Text("\0\xff");const saved=this;const value=():int64=>saved.p.x;assert(value()==n+3);assert(this.Total()>0);}Total():int64{return this.p.Total()+this.t.Total();}}
class Empty {constructor(){}Total():int64{return 7;}}
class A_B {C():int64{return 3;}}class A {B_C():int64{return 4;}}
class Explicit{value:int64=7;constructor(n:int64){this.value=n;}Total():int64{return this.value;}}
function Total(x:int64):int64{return x+10;}
const C:int64=5;
function Evaluate(x:int64):int64{
 const n=x%31;
 const box=new Bundle(n);let changed=box;changed.p.x=99;changed.t.text="changed";
 const Total=(v:int64):int64=>v+20;
 const bound=box.p.Total;
 const arrow=(v:int64):int64=>box.p.Total(v)+Total(v);
 const empty=new Text("");const label=new Text();
 assert(len(box.t.text)==69);assert(box.p.x==n+3);
 return box.Total()+bound()+arrow(2)+empty.Total()+label.Total()+new Empty().Total()+new A_B().C()+new A().B_C()+C+new Explicit(n).Total();
}
function result():int64{return Evaluate(5);}`

func classConstructorsOracle(x int64) int64 {
	type point struct{ x, y int64 }
	makePoint := func(x, y int64) point {
		adjusted := x + 2
		p := point{adjusted, y}
		p.x++
		if y < 0 {
			p.y -= 2
		} else {
			p.y += 2
		}
		return p
	}
	pointTotal := func(p point, extra int64) int64 { return p.x + p.y + extra }
	type text struct {
		text string
		rows [2]string
	}
	makeText := func(tail string) text {
		t := text{"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", [2]string{"left", "right"}}
		t.text += tail
		t.rows[1] += tail
		for i := 0; i < 3; i++ {
			t.text += "."
		}
		if len(tail) == 0 {
			return t
		}
		t.rows[0] = t.text
		return t
	}
	textTotal := func(t text) int64 { return int64(len(t.text) + len(t.rows[0]) + len(t.rows[1])) }
	n := x % 31
	box := struct {
		p point
		t text
	}{makePoint(n, n+1), makeText("\x00\xff")}
	changed := box
	changed.p.x = 99
	changed.t.text = "changed"
	bound := func() int64 { return pointTotal(box.p, box.p.x) }
	total := func(v int64) int64 { return v + 20 }
	arrow := func(v int64) int64 { return pointTotal(box.p, v) + total(v) }
	if len(box.t.text) != 69 || box.p.x != n+3 {
		panic("constructor oracle copy mismatch")
	}
	return pointTotal(box.p, box.p.x) + textTotal(box.t) + bound() + arrow(2) + textTotal(makeText("")) + textTotal(makeText("!")) + 7 + 3 + 4 + 5 + n
}

func TestCPPFrontendClassConstructorsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, classConstructorsSource, classConstructorsOracle)
}

func TestCPPFrontendClassConstructorsNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, classConstructorsSource, classConstructorsOracle)
}

func TestCPPFrontendClassMembersScope(t *testing.T) {
	const source = `class A {value:int64;Read(x:int64=this.value):int64{return this.value+x;}}
function Read(x:int64):int64{return x+10;}
function Evaluate(x:int64):int64{const n=x%31;const a=new A(n);const global=Read(1);{const Read=9;const bound=a.Read;const nested=():int64=>a.Read()+Read;return global+a.Read(3)+bound()+nested();}}
function result():int64{return Evaluate(5);}`
	checkScalarLoopDifferential(t, source, func(x int64) int64 {
		n := x % 31
		read := func(x int64) int64 { return x + 10 }
		member := func(v int64) int64 { return n + v }
		localRead := int64(9)
		bound := func() int64 { return member(n) }
		nested := func() int64 { return member(n) + localRead }
		return read(1) + member(3) + bound() + nested()
	})
}

func TestCPPFrontendClassConstructorsDefaultsAndWidths(t *testing.T) {
	checkScalarLoopDifferential(t, constructorDefaultsSource, constructorDefaultsOracle)
}

const constructorDefaultsSource = `const BASE:int64=7
class Byte {
 value:uint8=255
 constructor(early:boolean){if(early){return;}this.value++}
}
class Defaults {
 x:int64=BASE
 y:int64=this.x+2
 constructor(delta:int64=3){this.y+=delta}
}
class Handler {
 call:(x:int64)=>int64
 constructor(f:(x:int64)=>int64){this.call=f}
}
function Read(x:int64):int64{return x+2}
function Evaluate(x:int64):int64{
 const h=new Handler(Read)
 const value=new Byte(x<0)
 const defaults=new Defaults()
 return int64(value.value)+defaults.x+defaults.y+h.call(x%31)
}
function result():int64{return Evaluate(5)}`

func constructorDefaultsOracle(x int64) int64 {
	value := uint8(255)
	if x >= 0 {
		value++
	}
	first := int64(7)
	second := first + 2
	second += 3
	handler := struct{ call func(int64) int64 }{func(x int64) int64 { return x + 2 }}
	return int64(value) + first + second + handler.call(x%31)
}
