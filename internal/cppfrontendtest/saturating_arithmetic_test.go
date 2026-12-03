package cppfrontendtest

import (
	"fmt"
	"math/big"
	"strings"
	"testing"
)

const saturatingArithmeticSource = `function Negate(x:int64):int64{return saturatingMul(x,-1);}
function Evaluate(x:int64):int64{
 const values=[saturatingAdd(x,1),saturatingSub(x,1),Negate(x)];
 let state={value:values[0]};state.value=saturatingAdd(state.value,0);
 return state.value+values[1]+values[2];
}function result():int64{return Evaluate(5);}`

// Compute the mathematical result and clamp it with arbitrary precision,
// independently of native arithmetic, overflow intrinsics or their sign tests.
func saturatingReference(a, b *big.Int, bits uint, signed bool, op string) int64 {
	mod := new(big.Int).Lsh(big.NewInt(1), bits)
	limit := new(big.Int).Set(mod)
	minimum := new(big.Int)
	if signed {
		limit.Rsh(limit, 1)
		minimum.Neg(limit)
	}
	maximum := new(big.Int).Sub(limit, big.NewInt(1))
	normalize := func(v *big.Int) *big.Int {
		r := new(big.Int).Mod(v, mod)
		if signed && r.Cmp(limit) >= 0 {
			r.Sub(r, mod)
		}
		return r
	}
	a, b = normalize(a), normalize(b)
	r := new(big.Int)
	switch op {
	case "saturatingAdd":
		r.Add(a, b)
	case "saturatingSub":
		r.Sub(a, b)
	case "saturatingMul":
		r.Mul(a, b)
	}
	if r.Cmp(minimum) < 0 {
		r.Set(minimum)
	}
	if r.Cmp(maximum) > 0 {
		r.Set(maximum)
	}
	if signed {
		return r.Int64()
	}
	return int64(r.Uint64())
}

func TestCPPFrontendSaturatingArithmeticDifferential(t *testing.T) {
	for _, bits := range []uint{8, 16, 32, 64} {
		for _, signed := range []bool{true, false} {
			typ := "uint"
			if signed {
				typ = "int"
			}
			typ += fmt.Sprint(bits)
			limit := new(big.Int).Lsh(big.NewInt(1), bits)
			minimum := new(big.Int)
			if signed {
				limit.Rsh(limit, 1)
				minimum.Neg(limit)
			}
			maximum := new(big.Int).Sub(limit, big.NewInt(1))
			for _, op := range []string{"saturatingAdd", "saturatingSub", "saturatingMul"} {
				t.Run(typ+"/"+op, func(t *testing.T) {
					source := fmt.Sprintf(`function Evaluate(x:int64):int64{const b=x%%4==0?%s(-1):x%%4==1?%s(%s):x%%4==2?%s(%s):%s(3);return int64(%s(%s(x),b));}function result():int64{return Evaluate(5);}`, typ, typ, maximum, typ, minimum, typ, op, typ)
					checkScalarLoopDifferential(t, source, func(x int64) int64 {
						b := big.NewInt(3)
						switch x % 4 {
						case 0:
							b.SetInt64(-1)
						case 1:
							b.Set(maximum)
						case 2:
							b.Set(minimum)
						}
						return saturatingReference(big.NewInt(x), b, bits, signed, op)
					})
				})
			}
		}
	}
}

func TestCPPFrontendSaturatingArithmeticComposition(t *testing.T) {
	checkScalarLoopDifferential(t, saturatingArithmeticSource, func(x int64) int64 {
		a := saturatingReference(big.NewInt(x), big.NewInt(1), 64, true, "saturatingAdd")
		b := saturatingReference(big.NewInt(x), big.NewInt(1), 64, true, "saturatingSub")
		c := saturatingReference(big.NewInt(x), big.NewInt(-1), 64, true, "saturatingMul")
		return a + b + c
	})
	checkScalarLoopDifferential(t, `function saturatingAdd(a:int64,b:int64):int64{return a-b;}function Evaluate(x:int64):int64{return saturatingAdd(x,1);}function result():int64{return Evaluate(5);}`, func(x int64) int64 { return x - 1 })
}

func TestCPPFrontendSaturatingArithmeticRejections(t *testing.T) {
	for _, expr := range []string{"saturatingAdd()", "saturatingSub(1)", "saturatingMul(1,2,3)", "saturatingAdd(true,false)", "saturatingSub(int8(1),uint8(1))", "saturatingMul([1],[2])", "saturatingAdd({x:1},{x:2})", "saturatingAdd(uint8(1),256)"} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{const x=`+expr+`;return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted %s", expr)
		}
	}
}

func TestCPPFrontendSaturatingArithmeticSingleEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function A():int64{return 1;}function B():int64{return 2;}function result():int64{return saturatingAdd(A(),B());}`)
	if e != nil || strings.Count(string(out), `"op":"call"`) != 2 {
		t.Fatalf("duplicated operand: %v %s", e, d)
	}
	checkCPPFrontendTrap(t, `function result():int64{return saturatingMul(1,1/0);}`)
}
