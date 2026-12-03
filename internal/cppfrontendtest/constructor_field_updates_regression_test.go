package cppfrontendtest

import "testing"

// Preserve formerly rejected bodies as positive regression evidence for
// incoming-field writes and nested initialization joins.
const constructorFieldUpdatesFormerSource = `class Assigned{
 x:int64;y:int64;
 constructor(n:int64){this.x=0;if(n>0){this.x=n;this.y=n;}else{this.x=n;this.y=n;}}
 Read():int64{return 3*this.x+this.y;}
}
class Nested{
 x:int64;y:int64;
 constructor(n:int64){if(n>0){this.x=n;if(n>1){this.x+=1;this.y=n;}else{this.x+=2;this.y=n;}}else{this.x=n;this.y=n;}}
 Read():int64{return 3*this.x+this.y;}
}
function Evaluate(x:int64):int64{const n=x%31;return new Assigned(n).Read()+new Nested(n).Read();}
function result():int64{return Evaluate(5);}`

func constructorFieldUpdatesFormerOracle(x int64) int64 {
	n := x % 31
	type pair struct{ x, y int64 }
	assigned := func() pair {
		p := pair{}
		p.x = 0
		if n > 0 {
			p.x, p.y = n, n
		} else {
			p.x, p.y = n, n
		}
		return p
	}()
	nested := func() pair {
		var p pair
		if n > 0 {
			p.x = n
			if n > 1 {
				p.x++
				p.y = n
			} else {
				p.x += 2
				p.y = n
			}
		} else {
			p.x, p.y = n, n
		}
		return p
	}()
	return 3*assigned.x + assigned.y + 3*nested.x + nested.y
}

func TestCPPFrontendConstructorFieldUpdatesFormerDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, constructorFieldUpdatesFormerSource, constructorFieldUpdatesFormerOracle)
}

func TestCPPFrontendConstructorFieldUpdatesFormerNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, constructorFieldUpdatesFormerSource, constructorFieldUpdatesFormerOracle)
}
