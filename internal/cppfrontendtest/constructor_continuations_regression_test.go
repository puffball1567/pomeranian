package cppfrontendtest

import "testing"

// This complete early-return arm used to be rejected by leaf extraction.
// Keep the exact constructor body as positive evidence for guard splitting.
const constructorContinuationFormerLeafSource = `class A{
 x:int64;y:int64;
 constructor(n:int64){if(n>0){const v=n;this.x=v;this.y=n;return;}else{this.x=n;this.y=n;}}
 Read():int64{return this.x+this.y;}
}
function Evaluate(x:int64):int64{return new A(x%31).Read();}
function result():int64{return Evaluate(5);}`

func constructorContinuationFormerLeafOracle(x int64) int64 {
	type pair struct{ x, y int64 }
	construct := func(n int64) pair {
		if n > 0 {
			v := n
			return pair{v, n}
		} else {
			return pair{n, n}
		}
	}
	p := construct(x % 31)
	return p.x + p.y
}

func TestCPPFrontendConstructorContinuationsFormerLeafDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, constructorContinuationFormerLeafSource, constructorContinuationFormerLeafOracle)
}

func TestCPPFrontendConstructorContinuationsFormerLeafNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, constructorContinuationFormerLeafSource, constructorContinuationFormerLeafOracle)
}
