package cppfrontendtest

import "testing"

const classReadonlySyntaxSource = `
class Point {
 readonly x:uint8=1
 readonly y:uint8=x+1
 mutable:uint8=3
 get total():int64{return int64(this.x)+int64(this.y)+int64(this.mutable)}
}
type Alias=Point
class MutablePoint{x:uint8;y:uint8;mutable:uint8;}
class Custom {
 readonly x:int64
 readonly y:int64
 constructor(n:int64){this.x=n;switch(n<0){case true:this.x+=2;this.y=this.x+1;break;default:this.y=this.x+2;this.x+=3;}}
 get total():int64{return this.x+this.y}
}
function Evaluate(x:int64):int64{
 let p:Alias=new Alias(uint8(x))
 p.mutable++
 let [first,second]=[p,p]
 first.mutable+=2
 const c=new Custom(x%31)
 let sameLayout=new MutablePoint(uint8(x),2,3)
 sameLayout.x++
 let replacements:[2]Alias=[p,p]
 replacements[0]=new Alias(5)
 return p.total+first.total+second.total+c.total+new Point().total+int64(sameLayout.x)+replacements[0].total
}
function result():int64{return Evaluate(5)}`

func TestCPPFrontendClassReadonlySyntax(t *testing.T) {
	checkScalarLoopDifferential(t, classReadonlySyntaxSource, func(x int64) int64 {
		first := uint8(x)
		second := first + 1
		base := int64(first) + int64(second) + 4
		n := x % 31
		left, right := n+3, n+2
		if n < 0 {
			left, right = n+2, n+3
		}
		return 3*base + 2 + left + right + 6 + int64(first+1) + 14
	})
}
