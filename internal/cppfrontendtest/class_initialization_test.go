package cppfrontendtest

import (
	"strings"
	"testing"
)

const constructorBranchesSource = `class Unit {
 value:int64;
 constructor(n:int64){if(n<0){this.value=n-1;}else{this.value=n+1;}}
 Read(extra:int64=this.value):int64{return this.value+extra;}
}
class Packet {
 seed:int64=7;byte:uint8;rows:[2]int64;child:Unit;label:string;
 constructor(n:int64){
  if(n<0){
   if(n<-5){this.label="negative\0\xff";this.rows=[n,this.seed];this.byte=255;this.child=new Unit(n);}
   else{this.child=new Unit(n+2);this.byte=128;this.rows=[n+1,this.seed];this.label="short";}
  }else if(n==0){this.byte=0;this.label="zero";this.child=new Unit(0);this.rows=[this.seed,0];}
  else{this.rows=[n,this.seed];this.child=new Unit(n+3);this.label="positive";this.byte=127;}
  this.rows[0]+=this.child.value;this.byte++;this.label+="!";
  if(n==0){return;}this.seed+=1;
 }
 Total(extra:int64=this.child.Read()):int64{return this.seed+int64(this.byte)+this.rows[0]+this.rows[1]+len(this.label)+extra;}
}
function Plus(x:int64):int64{return x+2;}
function Minus(x:int64):int64{return x-3;}
class Handler{call:(x:int64)=>int64;constructor(flag:boolean){if(flag){this.call=Plus;}else{this.call=Minus;}}}
class Flags{ok:boolean;row:[2]uint8;constructor(flag:boolean){{if(flag){this.ok=true;}else{this.ok=false;}}{this.row=[255,0];}}}
function Evaluate(x:int64):int64{
 const n=x%31;const p=new Packet(n);let changed=p;changed.rows[0]=99;changed.label="changed";
 const bound=p.Total;const closure=(v:int64):int64=>p.Total(v);
 const h=new Handler(n<0);const flags=new Flags(n<0);
 assert(flags.ok==(n<0));assert(flags.row[0]==255);assert(flags.row[1]==0);
 return p.Total()+bound()+closure(3)+h.call(n);
}
function result():int64{return Evaluate(5);}`

func constructorBranchesOracle(x int64) int64 {
	type unit struct{ value int64 }
	makeUnit := func(n int64) unit {
		if n < 0 {
			return unit{n - 1}
		}
		return unit{n + 1}
	}
	type packet struct {
		seed  int64
		value uint8
		rows  [2]int64
		child unit
		label string
	}
	construct := func(n int64) packet {
		p := packet{seed: 7}
		if n < 0 {
			if n < -5 {
				p.label = "negative\x00\xff"
				p.rows = [2]int64{n, p.seed}
				p.value = 255
				p.child = makeUnit(n)
			} else {
				p.child = makeUnit(n + 2)
				p.value = 128
				p.rows = [2]int64{n + 1, p.seed}
				p.label = "short"
			}
		} else if n == 0 {
			p.value = 0
			p.label = "zero"
			p.child = makeUnit(0)
			p.rows = [2]int64{p.seed, 0}
		} else {
			p.rows = [2]int64{n, p.seed}
			p.child = makeUnit(n + 3)
			p.label = "positive"
			p.value = 127
		}
		p.rows[0] += p.child.value
		p.value++
		p.label += "!"
		if n == 0 {
			return p
		}
		p.seed++
		return p
	}
	n := x % 31
	p := construct(n)
	changed := p
	changed.rows[0], changed.label = 99, "changed"
	total := func(extra int64) int64 {
		return p.seed + int64(p.value) + p.rows[0] + p.rows[1] + int64(len(p.label)) + extra
	}
	handler := func(v int64) int64 { return v - 3 }
	if n < 0 {
		handler = func(v int64) int64 { return v + 2 }
	}
	return total(2*p.child.value) + total(2*p.child.value) + total(3) + handler(n)
}

func TestCPPFrontendClassInitializationDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, constructorBranchesSource, constructorBranchesOracle)
}

func TestCPPFrontendClassInitializationNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, constructorBranchesSource, constructorBranchesOracle)
}

func TestCPPFrontendClassInitializationSingleEvaluation(t *testing.T) {
	const source = `function Condition():boolean{return true;}function First():int64{return 3;}function Second():int64{return 4;}
class A{x:int64;y:int64;constructor(){if(Condition()){this.y=First();this.x=Second();}else{this.x=First();this.y=Second();}}}
function result():int64{const a=new A();return a.x+a.y;}`
	out, diagnostic, err := invoke(t, buildFrontend(t), source)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, diagnostic)
	}
	if strings.Count(string(out), `"op":"select"`) != 1 || strings.Count(string(out), `"op":"call"`) != 6 {
		t.Fatal("initialization must use one lazy branch and retain each RHS once")
	}
}
