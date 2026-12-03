package cppfrontendtest

import "testing"

func TestCPPFrontendConstructorSwitchesSyntax(t *testing.T) {
	const source = `class Scoped {
 value:int64
 constructor(n:int64) {
  switch(const key=n%3;key) {
   default: { this.value=key+7 }
   case 0: { this.value=n+3 }break
   case 1: { this.value=n+4 }break
  }
 }
}
type Alias=Scoped
class Continued {
 base:int64=7
 value:int64
 constructor(n:int64){
  if(n<0){this.base=n;this.value=n+1;return}
  else{switch(n%2){case 0:{this.base+=n;this.value=this.base+2}break;default:{this.value=n+3}}}
  this.value+=this.base
 }
}
function Evaluate(x:int64):int64{const n=x%31;const a=new Alias(n);const b=new Continued(n);return a.value+3*b.base+5*b.value}
function result():int64{return Evaluate(5)}`
	checkScalarLoopDifferential(t, source, func(x int64) int64 {
		n := x % 31
		value := n + 3
		if n%3 == 1 {
			value = n + 4
		}
		base, v := int64(7), n+3
		if n < 0 {
			base = n
			v = n + 1
		} else {
			if n%2 == 0 {
				base += n
				v = base + 2
			}
			v += base
		}
		return value + 3*base + 5*v
	})
}
