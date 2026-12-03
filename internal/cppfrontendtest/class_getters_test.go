package cppfrontendtest

import (
	"strconv"
	"testing"
)

const classGettersDeclarations = `function Plus(x:int64):int64{return x+3;}
function Minus(x:int64):int64{return x-2;}
type Info={count:int64;text:string};
type Fn=(x:int64)=>int64;
class Packet {
 n:int64;text:string;rows:[2]string;info:Info;call:Fn;
 get total():int64{return this.n+len(this.text)+len(this.rows[0])+len(this.rows[1])+this.info.count+len(this.info.text)+this.action(1);}
 get label():string{return this.text+"!";}
 get values():[2]string{return this.rows;}
 get detail():Info{return this.info;}
 get action():Fn{return this.call;}
 get active():boolean{return this.n<0;}
 get narrow():uint8{return uint8(this.n);}
 get self():Packet{return this;}
 Read(v:int64=this.total):int64{return v+this.total;}
}
class Factory{n:int64;get packet():Packet{return new Packet(this.n,formatInteger(this.n),["left","right"],{count:3,text:"meta"},Plus);}}
class Constructed{n:int64;value:int64;get total():int64{return this.n+this.value;}constructor(n:int64){this.n=n;this.value=n+2;this.value+=this.total;}}
class Ordinary{get:int64;set(n:int64):int64{return this.get+n;}}
class OrdinaryMethod{n:int64;get(v:int64):int64{return this.n+v;}}
type Alias=Packet;
`

const classGettersSource = classGettersDeclarations + `
function Evaluate(x:int64):int64{
 const n=x%31;const s="abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\0\xff"+formatInteger(x);
 let p=new Alias(n,s,[s+"left",s+"right"],{count:3,text:s+"meta"},n<0?Minus:Plus);
 const total=p.total;const saved=p.action;const label=p["label"];let rows=p.values;let detail=p.detail;let self=p.self;
 rows[0]="changed";detail.text="changed";self.text="changed";
 const before=p.total;p.text+="tail";p.rows[0]+="!";p.info.text+=".";
 const f=new Factory(n);const c=new Constructed(n);const ordinary=new Ordinary(n);const method=new OrdinaryMethod(n);
 const totalShadow=4;const action=5;
 return total+before+p.total+saved(1)+p.action(2)+len(label)+(p.active?7:2)+int64(p.narrow)+f.packet.total+c.total+ordinary.set(3)+method.get(4)+p.Read()+p.Read(5)+totalShadow+action;
}
function result():int64{return Evaluate(5);}`

type getterPacket struct {
	n     int64
	text  string
	rows  [2]string
	count int64
	info  string
	call  func(int64) int64
}

func (p getterPacket) total() int64 {
	return p.n + int64(len(p.text)+len(p.rows[0])+len(p.rows[1])) + p.count + int64(len(p.info)) + p.call(1)
}

func classGettersOracle(x int64) int64 {
	n := x % 31
	s := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\x00\xff" + strconv.FormatInt(x, 10)
	call := func(v int64) int64 { return v + 3 }
	if n < 0 {
		call = func(v int64) int64 { return v - 2 }
	}
	p := getterPacket{n, s, [2]string{s + "left", s + "right"}, 3, s + "meta", call}
	total := p.total()
	saved := p.call
	label := p.text + "!"
	before := p.total()
	p.text += "tail"
	p.rows[0] += "!"
	p.info += "."
	active := int64(2)
	if n < 0 {
		active = 7
	}
	f := getterPacket{n, strconv.FormatInt(n, 10), [2]string{"left", "right"}, 3, "meta", func(v int64) int64 { return v + 3 }}
	value := n + 2
	value += n + value
	return total + before + p.total() + saved(1) + p.call(2) + int64(len(label)) + active + int64(uint8(n)) + f.total() + n + value + (n + 3) + (n + 4) + 2*p.total() + 5 + p.total() + 4 + 5
}

func TestCPPFrontendClassGettersDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, classGettersSource, classGettersOracle)
}
func TestCPPFrontendClassGettersNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, classGettersSource, classGettersOracle)
}
