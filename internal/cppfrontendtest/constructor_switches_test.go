package cppfrontendtest

import (
	"strconv"
	"testing"
)

const constructorSwitchesDeclarations = `function Plus(x:int64):int64{return x+3;}
function Minus(x:int64):int64{return x-2;}
type Info={count:int64;text:string};
class Selected {
 text:string="root";rows:[2]string=["left","right"];info:Info={count:3,text:"meta"};
 byte:uint8=254;call:(v:int64)=>int64=Plus;x:int64;y:int64;
 constructor(n:int64,s:string){
  switch(n%5){
   case -2:
   case -1:{this.text=s+"neg";this.x=n;this.rows[0]+=s;}
   default:{this.info.count+=n;this.info.text+=s;}
   case 0:{this.x=n+2;this.y=this.x+this.info.count;this.byte+=uint8(3);}break;
   case 1:{let count=0;while(count<3){count++;if(count==2){continue;}this.rows[1]+="!";}
    this.x=n+4;this.y=this.x+len(this.rows[1]);this.call=Minus;break;}
   case 2:{if(n>0){this.x=n+5;this.y=this.x+1;break;}else{this.y=n+6;this.x=this.y+1;break;}}
   case 3:{this.text=s;this.x=n+7;switch(n%2){case 0:{this.y=this.x+2;}break;default:{this.y=this.x+3;}}
    this.info.text+=this.text;}break;
   case 4:{const base=n+8;this.x=base;this.y=base+1;}
  }
  this.text+="tail";this.rows[0]+=".";this.y+=this.x;
 }
 Total():int64{return 3*this.x+5*this.y+this.info.count+len(this.text)+len(this.rows[0])+len(this.rows[1])+len(this.info.text)+int64(this.byte)+this.call(1);}
}
class BooleanChoice{base:int64=7;value:int64;constructor(n:int64){switch(n<0){case true:{this.base=n;this.value=this.base+2;}break;default:{this.value=n;}}this.value+=this.base;}}
class StringChoice{text:string;value:int64;constructor(s:string){switch(s){case "a":case "b":{this.text=s+"!";this.value=len(this.text);}break;default:{this.text="fallback";this.value=7;}}}}
class SingleChoice{value:int64;constructor(n:int64){switch(n){default:{this.value=n+1;}break;}}}
class PrefixChoice{x:int64;y:int64;constructor(n:int64){if(n<0){this.x=n;switch(n%2){case 0:{this.x++;this.y=this.x+2;}break;default:{this.y=this.x+3;}}}else{this.x=n;this.y=n+1;}}}
`

const constructorSwitchesSource = constructorSwitchesDeclarations + `
function Evaluate(x:int64):int64{const n=x%31;const s="abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\0\xff"+formatInteger(x);
 const a=new Selected(n,s);let copy=a;copy.text="changed";copy.rows[0]="changed";copy.info.text="changed";
 const bound=a.Total;const b=new BooleanChoice(n);const c=new StringChoice(n%2==0?"a":"none");const d=new SingleChoice(n);const e=new PrefixChoice(n);
 return a.Total()+bound()+b.base+3*b.value+len(c.text)+5*c.value+d.value+3*e.x+7*e.y;}
function result():int64{return Evaluate(5);}`

type switchPacket struct {
	text  string
	rows  [2]string
	count int64
	info  string
	width uint8
	call  func(int64) int64
	x, y  int64
}

func constructSwitchPacket(n int64, s string) switchPacket {
	p := switchPacket{"root", [2]string{"left", "right"}, 3, "meta", 254, func(x int64) int64 { return x + 3 }, 0, 0}
	switch n % 5 {
	case -2, -1:
		p.text = s + "neg"
		p.x = n
		p.rows[0] += s
		fallthrough
	default:
		p.count += n
		p.info += s
		fallthrough
	case 0:
		p.x = n + 2
		p.y = p.x + p.count
		p.width += 3
	case 1:
		for i := 1; i <= 3; i++ {
			if i == 2 {
				continue
			}
			p.rows[1] += "!"
		}
		p.x = n + 4
		p.y = p.x + int64(len(p.rows[1]))
		p.call = func(x int64) int64 { return x - 2 }
	case 2:
		if n > 0 {
			p.x = n + 5
			p.y = p.x + 1
		} else {
			p.y = n + 6
			p.x = p.y + 1
		}
	case 3:
		p.text = s
		p.x = n + 7
		switch n % 2 {
		case 0:
			p.y = p.x + 2
		default:
			p.y = p.x + 3
		}
		p.info += p.text
	case 4:
		base := n + 8
		p.x = base
		p.y = base + 1
	}
	p.text += "tail"
	p.rows[0] += "."
	p.y += p.x
	return p
}

func (p switchPacket) total() int64 {
	return 3*p.x + 5*p.y + p.count + int64(len(p.text)+len(p.rows[0])+len(p.rows[1])+len(p.info)) + int64(p.width) + p.call(1)
}

func constructorSwitchesOracle(x int64) int64 {
	n := x % 31
	s := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\x00\xff" + strconv.FormatInt(x, 10)
	a := constructSwitchPacket(n, s)
	base, value := int64(7), n
	if n < 0 {
		base = n
		value = base + 2
	}
	value += base
	text, cvalue := "fallback", int64(7)
	if n%2 == 0 {
		text = "a!"
		cvalue = int64(len(text))
	}
	ex, ey := n, n+1
	if n < 0 {
		if n%2 == 0 {
			ex++
			ey = ex + 2
		} else {
			ey = ex + 3
		}
	}
	return 2*a.total() + base + 3*value + int64(len(text)) + 5*cvalue + n + 1 + 3*ex + 7*ey
}

func TestCPPFrontendConstructorSwitchesDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, constructorSwitchesSource, constructorSwitchesOracle)
}
func TestCPPFrontendConstructorSwitchesNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, constructorSwitchesSource, constructorSwitchesOracle)
}
