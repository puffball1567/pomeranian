package cppfrontendtest

import (
	"strconv"
	"testing"
)

const constructorCompletionSource = `class Completed {
 base:int64=7;x:int64;label:string;rows:[2]int64;byte:uint8;
 constructor(n:int64,s:string){
  let seed=n;
  if(n<0){
   seed+=3;const same=seed+this.base;this.x=same;
   this.label=s+"negative";this.rows=[this.x,seed];this.byte=255;this.byte++;
   const saved=this;const read=():int64=>saved.x;
   assert(read()==this.x);return;
  }
  this.x=seed+1;this.label=s+"positive";this.rows=[seed,this.x];this.byte=12;
  this.x+=2;this.label+="!";this.rows[1]+=this.x;
 }
 Total():int64{return this.base+this.x+len(this.label)+this.rows[0]+this.rows[1]+int64(this.byte);}
}
class AllPaths {
 x:int64;y:int64;label:string;
 constructor(n:int64,s:string){
  if(n<0){
   this.x=n-1;
   if(n%2==0){this.y=this.x+2;this.label=s+"even";return;}
   else {const local=this.x+3;this.y=local;this.label=s+"odd";return;}
  }else{
   let local=n+3;local+=2;
   {this.y=local;this.x=this.y+1;this.label=s+"all";return;}
  }
 }
 Total():int64{return this.x+this.y+len(this.label);}
}
class Prefix {
 x:int64;y:int64;
 constructor(n:int64){
  this.x=n;
  if(n==0){this.x+=3;this.y=this.x+2;return;}
  this.y=this.x+7;
 }
}
class GroupThenReturn {
 x:int64;y:int64;label:string;
 constructor(n:int64,s:string){
  if(n<0){
   if(n%2==0){const local=n-2;this.x=local;this.y=this.x+1;}
   else{const local=n+2;this.y=local;this.x=this.y+1;}
   this.label=s+"group";this.x+=this.y;return;
  }
  this.x=n;this.y=n+1;this.label=s+"tail";
 }
}
class OverloadedReturn {
 x:int64;label:string;
 constructor(n:int64,s:string="default"){
  if(n<0){this.x=n;this.label=s;return;}
  this.x=n+1;this.label=s+"!";
 }
 constructor(flag:boolean){
  if(flag){this.x=9;this.label="yes";return;}
  else{this.x=4;this.label="no";return;}
 }
}
class SwitchReturn {
 x:int64;y:int64;label:string;
 constructor(n:int64,s:string){
  switch(n%3){
   case -1:{const local=n-4;this.x=local;this.y=this.x+1;this.label=s+"minus";return;}
   case 0:{this.y=n+4;this.x=this.y+1;this.label=s+"zero";return;}
   default:{
    this.x=n;
    if(n<0){this.y=n-1;this.label=s+"below";return;}
    else{this.y=n+1;this.label=s+"above";return;}
   }
  }
 }
}
function Evaluate(x:int64):int64{
 const n=x%31;const s="abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\0\xff"+formatInteger(x);
 const a=new Completed(n,s);let copy=a;copy.label="changed";copy.rows[0]=999;
 const bound=a.Total;const b=new AllPaths(n,s);const c=new Prefix(n);
 const d=new GroupThenReturn(n,s);const e=new OverloadedReturn(n);const f=new OverloadedReturn(n%2==0);const g=new SwitchReturn(n,s);
 return a.Total()+bound()+b.Total()+c.x+c.y+d.x+d.y+len(d.label)+e.x+len(e.label)+f.x+len(f.label)+g.x+g.y+len(g.label);
}
function result():int64{let sum=0;for(let i=0;i<512;i++){sum+=Evaluate(i%61-30);}return sum;}`

func constructorCompletionOracle(x int64) int64 {
	n := x % 31
	// The labels use byte strings, including NUL and a non-UTF-8 byte.
	size := int64(64 + len(strconv.FormatInt(x, 10)))
	completed := func() int64 {
		seed := n
		if n < 0 {
			seed += 3
			first := seed + 7
			width := uint8(255)
			width++
			return 7 + first + size + 8 + first + seed + int64(width)
		}
		first := seed + 1
		row := [2]int64{seed, first}
		first += 2
		row[1] += first
		return 7 + first + size + 9 + row[0] + row[1] + 12
	}()
	all := func() int64 {
		if n < 0 {
			first := n - 1
			if n%2 == 0 {
				return first + first + 2 + size + 4
			}
			return first + first + 3 + size + 3
		}
		local := n + 5
		return local + 1 + local + size + 3
	}()
	prefix := func() int64 {
		first := n
		if n == 0 {
			first += 3
			return first + first + 2
		}
		return first + first + 7
	}()
	group := func() int64 {
		if n < 0 {
			var first, second int64
			if n%2 == 0 {
				first = n - 2
				second = first + 1
			} else {
				second = n + 2
				first = second + 1
			}
			first += second
			return first + second + size + 5
		}
		return n + n + 1 + size + 4
	}()
	overload := n + 1 + 8
	if n < 0 {
		overload = n + 7
	}
	boolean := int64(4 + 2)
	if n%2 == 0 {
		boolean = 9 + 3
	}
	switchResult := func() int64 {
		switch n % 3 {
		case -1:
			first := n - 4
			return first + first + 1 + size + 5
		case 0:
			second := n + 4
			return second + 1 + second + size + 4
		default:
			if n < 0 {
				return n + n - 1 + size + 5
			}
			return n + n + 1 + size + 5
		}
	}()
	return 2*completed + all + prefix + group + overload + boolean + switchResult
}

func TestCPPFrontendConstructorCompletionDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, constructorCompletionSource, constructorCompletionOracle)
}

func TestCPPFrontendConstructorCompletionNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, constructorCompletionSource, constructorCompletionOracle)
}
