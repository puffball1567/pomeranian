package cppfrontendtest

import (
	"strconv"
	"testing"
)

const constructorContinuationsDeclarations = `function Plus(v:int64):int64{return v+3;}
function Minus(v:int64):int64{return v-2;}
class Forward {
 base:int64=7;x:int64;label:string;rows:[2]int64;byte:uint8;call:(v:int64)=>int64;
 constructor(n:int64,s:string){
  const same=19;
  if(n<0){
   const same=n+3;this.x=same;this.label=s+"negative";this.rows=[this.x,n];this.byte=255;this.byte++;this.call=Plus;
   const saved=this;const read=():int64=>saved.x;assert(read()==this.x);return;
  }else{
   let seed=n;seed+=4;const same=seed+2;
   this.x=seed+same;this.label=s+"positive";this.rows=[same,this.x];this.rows[1]+=this.x;this.call=Minus;
   this.byte=254;let count=0;while(count<3){this.byte++;count++;}
  }
  assert(same==19);this.x+=same+this.call(1);this.label+="!";this.rows[0]+=this.base;
 }
 Total():int64{return this.base+this.x+len(this.label)+this.rows[0]+this.rows[1]+this.call(1)+int64(this.byte);}
}
class Reverse {
 base:int64=3;x:int64;label:string;rows:[2]int64;
 constructor(n:int64,s:string){
  const outer=13;
  if(n>=0){
   const seed=n+3;
   if(seed%2==0){const outer=seed+1;this.x=outer;this.label=s+"even";this.rows=[this.x,seed];}
   else{const outer=seed+2;this.label=s+"odd";this.x=outer;this.rows=[seed,this.x];}
  }else{
   if(n%2==0){this.x=n-4;this.label=s+"low";this.rows=[n,this.x];this.base+=3;return;}
   else{this.label=s+"lower";this.x=n-5;this.rows=[this.x,n];return;}
  }
  assert(outer==13);this.x+=this.base;this.label+="tail";this.rows[0]+=this.x;
 }
 Total():int64{return this.base+this.x+len(this.label)+this.rows[0]+this.rows[1];}
}
class Prefix {
 x:int64;y:int64;
 constructor(n:int64){
  this.x=n;
  if(n==0){this.y=this.x+2;return;}
  else{let seed=this.x+3;for(let i=0;i<3;i++){if(i==1){continue;}seed+=i;}this.y=seed;}
  this.x+=2;this.y+=this.x;
 }
}
class Ready {
 x:int64=0;label:string="initial";
 constructor(n:int64,s:string){
  let seed=2;
  if(n<0){this.x=seed;this.label=s+"early";return;}
  else{seed+=n;this.x=seed;this.label=s;{const seed=99;assert(seed==99);}}
  this.x+=seed;this.label+="done";
 }
}
class Deferred {
 x:int64;y:int64;label:string;
 constructor(n:int64,s:string){
  if(n<0){this.x=n;this.y=n-1;this.label=s+"early";return;}
  else{const local=n+1;this.x=local;this.x+=2;}
  this.y=this.x+3;this.label=s+"late";
 }
}
`

const constructorContinuationsSource = constructorContinuationsDeclarations + `
function Evaluate(x:int64):int64{
 const n=x%31;const s="abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\0\xff"+formatInteger(x);
 const a=new Forward(n,s);let copy=a;copy.label="changed";copy.rows[0]=999;
 const bound=a.Total;const b=new Reverse(n,s);const c=new Prefix(n);const d=new Ready(n,s);const e=new Deferred(n,s);
 return a.Total()+bound()+b.Total()+c.x+c.y+d.x+len(d.label)+e.x+e.y+len(e.label);
}
function result():int64{return Evaluate(5);}`

type continuationForward struct {
	base  int64
	x     int64
	label string
	rows  [2]int64
	width uint8
	call  func(int64) int64
}

func constructContinuationForward(n int64, s string) continuationForward {
	p := continuationForward{base: 7}
	same := int64(19)
	if n < 0 {
		same := n + 3
		p.x = same
		p.label = s + "negative"
		p.rows = [2]int64{p.x, n}
		p.width = 255
		p.width++
		p.call = func(v int64) int64 { return v + 3 }
		return p
	} else {
		seed := n
		seed += 4
		same := seed + 2
		p.x = seed + same
		p.label = s + "positive"
		p.rows = [2]int64{same, p.x}
		p.rows[1] += p.x
		p.call = func(v int64) int64 { return v - 2 }
		p.width = 254
		for count := 0; count < 3; count++ {
			p.width++
		}
	}
	p.x += same + p.call(1)
	p.label += "!"
	p.rows[0] += p.base
	return p
}

func constructorContinuationsOracle(x int64) int64 {
	n := x % 31
	s := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\x00\xff" + strconv.FormatInt(x, 10)
	a := constructContinuationForward(n, s)
	total := a.base + a.x + int64(len(a.label)) + a.rows[0] + a.rows[1] + a.call(1) + int64(a.width)
	reverse := func() int64 {
		base := int64(3)
		var first int64
		var label string
		var rows [2]int64
		if n >= 0 {
			seed := n + 3
			if seed%2 == 0 {
				first, label, rows = seed+1, s+"even", [2]int64{seed + 1, seed}
			} else {
				first, label, rows = seed+2, s+"odd", [2]int64{seed, seed + 2}
			}
		} else {
			if n%2 == 0 {
				first, label, rows = n-4, s+"low", [2]int64{n, n - 4}
				base += 3
				return base + first + int64(len(label)) + rows[0] + rows[1]
			} else {
				first, label, rows = n-5, s+"lower", [2]int64{n - 5, n}
				return base + first + int64(len(label)) + rows[0] + rows[1]
			}
		}
		first += base
		label += "tail"
		rows[0] += first
		return base + first + int64(len(label)) + rows[0] + rows[1]
	}()
	prefix := func() int64 {
		first := n
		if n == 0 {
			return first + first + 2
		} else {
			seed := first + 3
			for i := int64(0); i < 3; i++ {
				if i == 1 {
					continue
				}
				seed += i
			}
			first += 2
			return first + seed + first
		}
	}()
	ready := func() int64 {
		seed := int64(2)
		if n < 0 {
			return seed + int64(len(s+"early"))
		} else {
			seed += n
		}
		return 2*seed + int64(len(s+"done"))
	}()
	deferred := func() int64 {
		if n < 0 {
			return n + n - 1 + int64(len(s+"early"))
		} else {
			local := n + 1
			first := local
			first += 2
			second := first + 3
			return first + second + int64(len(s+"late"))
		}
	}()
	return 2*total + reverse + prefix + ready + deferred
}

func TestCPPFrontendConstructorContinuationsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, constructorContinuationsSource, constructorContinuationsOracle)
}

func TestCPPFrontendConstructorContinuationsNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, constructorContinuationsSource, constructorContinuationsOracle)
}

func TestCPPFrontendConstructorContinuationsSyntax(t *testing.T) {
	const source = `type CounterAlias=Counter
class Counter {
 value:int32
 ready:boolean
 label:string
 constructor(n:int32,s:string="default") {
  if(n<0) {
   this.value=n
   this.ready=true
   this.label=s+"early"
   return
  } else {
   const adjusted=n+int32(2)
   this.value=adjusted
   this.ready=false
   this.label=s
  }
  this.value++
  this.ready=!this.ready
  this.label+="!"
 }
 Read():int64 { return int64(this.value)+len(this.label)+(this.ready?1:0) }
}
function Evaluate(x:int64):int64 {
 const a=new CounterAlias(int32(x%31))
 const read=a.Read
 return read()
}
function result():int64 { return Evaluate(5) }`
	checkScalarLoopDifferential(t, source, func(x int64) int64 {
		n := int32(x % 31)
		if n < 0 {
			return int64(n) + int64(len("defaultearly")) + 1
		}
		n += 2
		n++
		return int64(n) + int64(len("default!")) + 1
	})
}
