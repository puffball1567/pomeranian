package cppfrontendtest

import "testing"

const constructorLeavesSource = `function Plus(x:int64):int64{return x+3;}
function Minus(x:int64):int64{return x-2;}
class Leaf{
 base:int64=7;x:int64;y:int64;label:string;rows:[2]int64;call:(x:int64)=>int64;byte:uint8;
 constructor(n:int64){
  let seed=n+2;n+=1;
  if(n<0){
   const first=seed+this.base;let row=[first,n];row[1]+=1;
   const read=(delta:int64):int64=>first+delta;
   this.x=read(0);this.x+=1;this.y=this.x+row[1];
   this.label="negative\0\xff";this.label+="!";this.rows=[this.x,this.y];this.rows[0]+=1;
   this.call=Plus;this.byte=255;this.byte++;
   const saved=this;assert(saved.Read()==this.x+this.y);
  }else{
   const first=n+this.base;let row=[seed,first];row[0]+=2;
   this.y=row[1];this.x=this.y+row[0];this.label="positive";
   this.rows=[this.x,this.y];this.call=Minus;this.byte=127;
   let summary=this.x;summary+=this.y;assert(this.Read()==summary);
  }
  this.x+=1;assert(seed==n+1);
 }
 Read():int64{return this.x+this.y;}
 Total(extra:int64=this.Read()):int64{return this.base+this.x+this.y+len(this.label)+this.rows[0]+this.rows[1]+this.call(1)+int64(this.byte)+extra;}
}
class Scoped{x:int64;y:int64;constructor(n:int64){{const delta=n+2;this.x=delta;this.y=this.x+1;}}}
class Shadow{x:int64;y:int64;constructor(n:int64){const same=9;if(n<0){const same=n+3;this.x=same;this.y=this.x+1;}else{this.x=same;this.y=this.x+2;}assert(same==9);}}
function Evaluate(x:int64):int64{
 const n=x%31;const a=new Leaf(n);let copy=a;copy.label="changed";copy.rows[0]=99;
 const bound=a.Total;const s=new Scoped(n);const shadow=new Shadow(n);
 return a.Total()+bound()+s.x+s.y+shadow.x+shadow.y;
}
function result():int64{return Evaluate(5);}`

func constructorLeavesOracle(x int64) int64 {
	n := x % 31
	base := int64(7)
	seed, adjusted := n+2, n+1
	var first, second int64
	var label string
	var row [2]int64
	var width uint8
	callback := func(v int64) int64 { return v - 2 }
	if adjusted < 0 {
		local := [2]int64{seed + base, adjusted}
		local[1]++
		first = local[0]
		first++
		second = first + local[1]
		label = "negative\x00\xff" + "!"
		row = [2]int64{first, second}
		row[0]++
		callback = func(v int64) int64 { return v + 3 }
		width = 255
		width++
	} else {
		local := [2]int64{seed, adjusted + base}
		local[0] += 2
		second = local[1]
		first = second + local[0]
		label = "positive"
		row = [2]int64{first, second}
		width = 127
	}
	first++
	total := base + first + second + int64(len(label)) + row[0] + row[1] + callback(1) + int64(width) + first + second
	var sx, sy int64
	if n < 0 {
		sx = n + 3
		sy = sx + 1
	} else {
		sx = 9
		sy = sx + 2
	}
	return 2*total + (n + 2) + (n + 3) + sx + sy
}

func TestCPPFrontendConstructorLeavesDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, constructorLeavesSource, constructorLeavesOracle)
}

func TestCPPFrontendConstructorLeavesNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, constructorLeavesSource, constructorLeavesOracle)
}
