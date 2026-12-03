package cppfrontendtest

import "testing"

const integerOperatorsSource = `function Evaluate(x:int64):int64 {
 let a=x;
 a/=3;a%=7;a|=32;a&=63;a^=21;a<<=2;a>>=1;
 return a+~x;
}
function result():int64{return Evaluate(5);}`

func integerOperatorsOracle(x int64) int64 {
	a := x
	a /= 3
	a %= 7
	a |= 32
	a &= 63
	a ^= 21
	a <<= 2
	a >>= 1
	return a + ^x
}

func TestCPPFrontendIntegerOperatorsDifferential(t *testing.T) {
	for _, tc := range []struct {
		name, expression string
		oracle           func(int64) int64
	}{
		{"division", "x/3", func(x int64) int64 { return x / 3 }},
		{"remainder", "x%3", func(x int64) int64 { return x % 3 }},
		{"division minimum", "x/-1", func(x int64) int64 { return x / -1 }},
		{"remainder minimum", "x%-1", func(x int64) int64 { return x % -1 }},
		{"and", "x&85", func(x int64) int64 { return x & 85 }},
		{"or", "x|85", func(x int64) int64 { return x | 85 }},
		{"xor", "x^85", func(x int64) int64 { return x ^ 85 }},
		{"complement", "~x", func(x int64) int64 { return ^x }},
		{"left shift", "x<<(x&127)", func(x int64) int64 { return x << (x & 127) }},
		{"right shift", "x>>(x&127)", func(x int64) int64 { return x >> (x & 127) }},
		// Go groups bitwise/shift operators differently; spell out the source
		// language's TS/C++ grouping in the independent oracle.
		{"precedence", "x|6^3&7<<1+1", func(x int64) int64 { return x | (6 ^ (3 & (7 << (1 + 1)))) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "function Evaluate(x:int64):int64{return " + tc.expression + ";}function result():int64{return Evaluate(5);}"
			checkScalarLoopDifferential(t, source, tc.oracle)
		})
	}
	t.Run("compound assignments", func(t *testing.T) {
		checkScalarLoopDifferential(t, integerOperatorsSource, integerOperatorsOracle)
	})
}

func TestCPPFrontendIntegerOperatorRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`return true/2;`, `return 1%false;`, `return true&false;`,
		`return true|false;`, `return true^false;`, `return ~true;`,
		`return 1<<false;`, `return true>>1;`, `return 1>>>2;`,
		`let x=1;x<<=true;return x;`, `const x=3;x/=2;return x;`,
		`let x=true;x&=false;return 0;`, `return 1&2==2;`,
	} {
		out, diagnostic, err := invoke(t, frontend, "function result():int64{"+body+"}")
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid operator accepted: %s: %v", body, err)
		}
	}
}

func TestCPPFrontendIntegerTraps(t *testing.T) {
	for _, expression := range []string{"x/0", "x%0", "x<<-1", "x>>-1"} {
		t.Run(expression, func(t *testing.T) {
			checkCPPFrontendTrap(t, "function result():int64{let x=3;return "+expression+";}")
		})
	}
}
