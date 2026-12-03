package cppfrontendtest

import (
	"fmt"
	"math/big"
	"strings"
	"testing"
)

const checkedArithmeticSource = `type Checked={value:int64,overflow:boolean};
function Product(a:int64,b:int64):Checked{return checkedMul(a,b);}
function Evaluate(x:int64):int64{
 const {value,overflow}=Product(x,3);
 const sum=checkedAdd(value,x); const difference=checkedSub(sum.value,1);
 let copy=difference;copy.value=0;
 assert(copy.overflow==difference.overflow);
 return difference.value+(overflow?1:0)+(sum.overflow?2:0)+(difference.overflow?4:0);
}function result():int64{return Evaluate(5);}`

// Arbitrary-precision arithmetic is independent of the target overflow intrinsics.
func checkedOracle(x int64, bits uint, signed bool, op string) (int64, bool) {
	mod := new(big.Int).Lsh(big.NewInt(1), bits)
	a := new(big.Int).Mod(big.NewInt(x), mod)
	limit := new(big.Int).Set(mod)
	minimum := new(big.Int)
	if signed {
		limit.Rsh(limit, 1)
		minimum.Neg(limit)
		if a.Cmp(limit) >= 0 {
			a.Sub(a, mod)
		}
	}
	maximum := new(big.Int).Sub(limit, big.NewInt(1))
	b := new(big.Int).Set(maximum)
	if x%2 == 0 {
		b.SetInt64(3)
	}
	r := new(big.Int)
	switch op {
	case "checkedAdd":
		r.Add(a, b)
	case "checkedSub":
		r.Sub(a, b)
	case "checkedMul":
		r.Mul(a, b)
	}
	overflow := r.Cmp(minimum) < 0 || r.Cmp(maximum) > 0
	r.Mod(r, mod)
	if signed && r.Cmp(limit) >= 0 {
		r.Sub(r, mod)
	}
	if !signed {
		return int64(r.Uint64()), overflow
	}
	return r.Int64(), overflow
}

func TestCPPFrontendCheckedArithmeticDifferential(t *testing.T) {
	for _, bits := range []uint{8, 16, 32, 64} {
		for _, signed := range []bool{true, false} {
			typ := "uint"
			if signed {
				typ = "int"
			}
			typ += fmt.Sprint(bits)
			limit := new(big.Int).Lsh(big.NewInt(1), bits)
			if signed {
				limit.Rsh(limit, 1)
			}
			maximum := new(big.Int).Sub(limit, big.NewInt(1)).String()
			for _, op := range []string{"checkedAdd", "checkedSub", "checkedMul"} {
				for _, flag := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/%s/overflow=%v", typ, op, flag), func(t *testing.T) {
						result := "int64(r.value)"
						if flag {
							result = "r.overflow?1:0"
						}
						source := fmt.Sprintf(`function Evaluate(x:int64):int64{const a=%s(x);const b=x%%2==0?%s(3):%s(%s);const r=%s(a,b);return %s;}function result():int64{return Evaluate(5);}`, typ, typ, typ, maximum, op, result)
						checkScalarLoopDifferential(t, source, func(x int64) int64 {
							value, overflow := checkedOracle(x, bits, signed, op)
							if flag {
								if overflow {
									return 1
								}
								return 0
							}
							return value
						})
					})
				}
			}
		}
	}
}

func TestCPPFrontendCheckedArithmeticComposition(t *testing.T) {
	checkScalarLoopDifferential(t, checkedArithmeticSource, func(x int64) int64 {
		// Explicit range checks for this independent signed-64 composition.
		product := x * 3
		sum := product + x
		difference := sum - 1
		p := new(big.Int).Mul(big.NewInt(x), big.NewInt(3))
		s := new(big.Int).Add(big.NewInt(product), big.NewInt(x))
		d := new(big.Int).Sub(big.NewInt(sum), big.NewInt(1))
		if !p.IsInt64() {
			difference++
		}
		if !s.IsInt64() {
			difference += 2
		}
		if !d.IsInt64() {
			difference += 4
		}
		return difference
	})
}

func TestCPPFrontendCheckedArithmeticRejections(t *testing.T) {
	for _, expr := range []string{"checkedAdd()", "checkedSub(1)", "checkedMul(1,2,3)", "checkedAdd(true,false)", "checkedSub(int8(1),uint8(1))", "checkedMul([1],[2])", "checkedAdd({x:1},{x:2})", "checkedAdd(uint8(1),256)"} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{const x=`+expr+`;return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted %s", expr)
		}
	}
}

func TestCPPFrontendCheckedArithmeticSingleEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function A():int64{return 1;}function B():int64{return 2;}function result():int64{return checkedAdd(A(),B()).value;}`)
	if e != nil || strings.Count(string(out), `"op":"call"`) != 2 {
		t.Fatalf("duplicated operand: %v %s", e, d)
	}
	checkCPPFrontendTrap(t, `function result():int64{return checkedMul(1,1/0).value;}`)
}
