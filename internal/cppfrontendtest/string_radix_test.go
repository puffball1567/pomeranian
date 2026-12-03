package cppfrontendtest

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

const stringRadixSource = `function Evaluate(x:int64):int64{
 let sum=0;
 for(let base=2;base<=36;base++){
  const text=formatInteger(x,base);const parsed=parseInteger<int64>(text,base);
  assert(parsed.ok);assert(parsed.value==x);
  for(const [i,b] of text.entries()){sum+=int64(b)*(i+1);}
 }
 assert(parseInteger<uint8>("FF",16).value==uint8(255));
 assert(!parseInteger<uint8>("100",16).ok);assert(!parseInteger<int8>("80",16).ok);
 assert(parseInteger<int8>("-80",16).value==int8(-128));
 assert(!parseInteger<int64>("+-1",16).ok);assert(!parseInteger<uint64>("-0",16).ok);
 assert(!parseInteger<int64>("0xff",16).ok);assert(!parseInteger<int64>("2",2).ok);
 assert(parseInteger<int64>("+000Z",36).value==35);return sum;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendStringRadixDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, stringRadixSource, func(x int64) int64 {
		var sum int64
		for base := 2; base <= 36; base++ {
			for i, b := range []byte(strconv.FormatInt(x, base)) {
				sum += int64(b) * int64(i+1)
			}
		}
		return sum
	})
}

func TestCPPFrontendStringRadixWidths(t *testing.T) {
	for _, typ := range []string{"int8", "uint8", "int16", "uint16", "int32", "uint32", "int64", "uint64"} {
		t.Run(typ, func(t *testing.T) {
			source := fmt.Sprintf(`function Evaluate(x:int64):int64{const value=%s(x);let total=0;
   for(let base=2;base<=36;base++){
    const text=formatInteger(value,uint8(base));const p=parseInteger<%s>(text,uint64(base));assert(p.ok);assert(p.value==value);
    for(const b of text){total+=int64(b);}
   }return total;}function result():int64{return Evaluate(5);}`, typ, typ)
			checkScalarLoopDifferential(t, source, func(x int64) int64 {
				bits, _ := strconv.Atoi(strings.TrimLeft(typ, "uint"))
				unsigned := strings.HasPrefix(typ, "u")
				var total int64
				for base := 2; base <= 36; base++ {
					var s string
					if unsigned {
						v := uint64(x)
						if bits < 64 {
							v &= (uint64(1) << bits) - 1
						}
						s = strconv.FormatUint(v, base)
					} else {
						v := x
						if bits < 64 {
							v = (x << (64 - bits)) >> (64 - bits)
						}
						s = strconv.FormatInt(v, base)
					}
					for _, b := range []byte(s) {
						total += int64(b)
					}
				}
				return total
			})
		})
	}
}

func TestCPPFrontendStringRadixRejections(t *testing.T) {
	for _, call := range []string{`formatInteger(1,true)`, `formatInteger(1,"16")`, `parseInteger<int64>("1",false)`, `parseInteger<int64>("1",2,3)`} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{const value=`+call+`;return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted %s", call)
		}
	}
}

func TestCPPFrontendStringRadixTraps(t *testing.T) {
	for _, base := range []string{"-1", "0", "1", "37", "uint64(18446744073709551615)"} {
		for _, call := range []string{`formatInteger(1,` + base + `)`, `parseInteger<int64>("",` + base + `)`} {
			checkCPPFrontendTrap(t, `function result():int64{const value=`+call+`;return 0;}`)
		}
	}
}

func TestCPPFrontendStringRadixSingleEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function V():int64{return 42;}function B():int64{return 16;}function S():string{return "2a";}function result():int64{return len(formatInteger(V(),B()))+parseInteger<int64>(S(),B()).value;}`)
	if e != nil || strings.Count(string(out), `"op":"call"`) != 4 {
		t.Fatalf("operands: %v %s", e, d)
	}
}
