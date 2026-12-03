package cppfrontendtest

import (
	"strconv"
	"testing"
)

const constructorFieldUpdatesDeclarations = `function Plus(v:int64):int64{return v+3;}
function Minus(v:int64):int64{return v-2;}
type Info={count:int64;text:string};
class Updated {
 text:string="initial";rows:[2]string=["left","right"];info:Info={count:3,text:"meta"};
 byte:uint8=254;flag:boolean=false;call:(v:int64)=>int64=Plus;x:int64;y:int64;label:string;
 constructor(n:int64,s:string){
  this.text=s;this.rows=[s+"left",s+"right"];this.info.text=s+"meta";
  if(n<0){
   this.text+="-";let i=0;while(i<3){i++;if(i==2){continue;}this.rows[0]+="!";}
   this.rows[1]+=this.text;this.info.text+="N";this.info.count+=n;
   this.byte+=uint8(3);this.flag=!this.flag;this.call=Minus;this.x=this.info.count;
   if(n%2==0){this.info.count+=this.x;this.y=this.info.count+2;this.label=this.text+"even";}
   else{this.byte++;this.y=this.x+3;this.label=this.info.text+"odd";}
   const saved=this;const read=():int64=>saved.x;assert(read()==this.x);
  }else{
   const local=n+4;this.y=local;this.x=this.y+this.info.count;this.label=this.text+"positive";
   this.info.count+=this.x;
   if(n%2==0){this.text+="E";this.rows[0]=this.text;}else{this.rows[1]+="O";}
   this.byte++;
  }
  this.text+="tail";this.rows[0]+=".";this.info.text+="!";this.y+=this.x;
 }
 Total():int64{return 3*this.x+5*this.y+this.info.count+len(this.text)+len(this.label)+len(this.rows[0])+len(this.rows[1])+len(this.info.text)+(this.flag?17:2)+int64(this.byte)+this.call(1);}
}
class Ordered {
 base:int64=7;rows:[2]int64=[1,2];value:int64;
 constructor(n:int64){
  if(n<0){this.base=n;this.value=this.base+2;this.rows[1]+=this.value;}
  else{this.value=n;this.rows[0]+=3;}
  this.value+=this.base;
 }
}
class ScopedUpdate {
 text:string="root";base:int64=2;value:int64;
 constructor(n:int64){{this.text+="!";this.base+=n;this.value=this.base+len(this.text);}}
}
class EarlyUpdate {
 base:int64=7;x:int64;y:int64;
 constructor(n:int64){
  if(n<0){this.base+=n;this.x=this.base;this.y=this.x+1;return;}
  else{this.base+=n+1;this.x=this.base+2;}
  this.y=this.x+this.base;this.base++;
 }
}
`

const constructorFieldUpdatesSource = constructorFieldUpdatesDeclarations + `
function Evaluate(x:int64):int64{
 const n=x%31;const s="abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\0\xff"+formatInteger(x);
 const a=new Updated(n,s);let copy=a;copy.text="changed";copy.rows[0]="changed";copy.info.text="changed";
 const bound=a.Total;const b=new Ordered(n);const c=new ScopedUpdate(n);const d=new EarlyUpdate(n);
 return a.Total()+bound()+3*b.base+5*b.value+b.rows[0]+2*b.rows[1]+c.base+c.value+len(c.text)+d.base+3*d.x+5*d.y;
}
function result():int64{return Evaluate(5);}`

type updatedPacket struct {
	text  string
	rows  [2]string
	count int64
	info  string
	width uint8
	flag  bool
	call  func(int64) int64
	x, y  int64
	label string
}

func constructUpdatedPacket(n int64, s string) updatedPacket {
	p := updatedPacket{"initial", [2]string{"left", "right"}, 3, "meta", 254, false, func(v int64) int64 { return v + 3 }, 0, 0, ""}
	p.text = s
	p.rows = [2]string{s + "left", s + "right"}
	p.info = s + "meta"
	if n < 0 {
		p.text += "-"
		for i := 1; i <= 3; i++ {
			if i == 2 {
				continue
			}
			p.rows[0] += "!"
		}
		p.rows[1] += p.text
		p.info += "N"
		p.count += n
		p.width += 3
		p.flag = !p.flag
		p.call = func(v int64) int64 { return v - 2 }
		p.x = p.count
		if n%2 == 0 {
			p.count += p.x
			p.y = p.count + 2
			p.label = p.text + "even"
		} else {
			p.width++
			p.y = p.x + 3
			p.label = p.info + "odd"
		}
	} else {
		local := n + 4
		p.y = local
		p.x = p.y + p.count
		p.label = p.text + "positive"
		p.count += p.x
		if n%2 == 0 {
			p.text += "E"
			p.rows[0] = p.text
		} else {
			p.rows[1] += "O"
		}
		p.width++
	}
	p.text += "tail"
	p.rows[0] += "."
	p.info += "!"
	p.y += p.x
	return p
}

func (p updatedPacket) total() int64 {
	flag := int64(2)
	if p.flag {
		flag = 17
	}
	return 3*p.x + 5*p.y + p.count + int64(len(p.text)+len(p.label)+len(p.rows[0])+len(p.rows[1])+len(p.info)) + flag + int64(p.width) + p.call(1)
}

func constructorFieldUpdatesOracle(x int64) int64 {
	n := x % 31
	s := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\x00\xff" + strconv.FormatInt(x, 10)
	a := constructUpdatedPacket(n, s)
	ordered := func() int64 {
		base, rows := int64(7), [2]int64{1, 2}
		var value int64
		if n < 0 {
			base = n
			value = base + 2
			rows[1] += value
		} else {
			value = n
			rows[0] += 3
		}
		value += base
		return 3*base + 5*value + rows[0] + 2*rows[1]
	}()
	scoped := func() int64 {
		text, base := "root", int64(2)
		text += "!"
		base += n
		value := base + int64(len(text))
		return base + value + int64(len(text))
	}()
	early := func() int64 {
		base := int64(7)
		if n < 0 {
			base += n
			first, second := base, base+1
			return base + 3*first + 5*second
		} else {
			base += n + 1
			first := base + 2
			second := first + base
			base++
			return base + 3*first + 5*second
		}
	}()
	return 2*a.total() + ordered + scoped + early
}

func TestCPPFrontendConstructorFieldUpdatesDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, constructorFieldUpdatesSource, constructorFieldUpdatesOracle)
}

func TestCPPFrontendConstructorFieldUpdatesNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, constructorFieldUpdatesSource, constructorFieldUpdatesOracle)
}
