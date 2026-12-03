package cppfrontendtest

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"testing"
)

func TestCPPFrontendStringIntegerWidths(t *testing.T) {
	for _, bits := range []int{8, 16, 32, 64} {
		for _, signed := range []bool{true, false} {
			name := fmt.Sprintf("uint%d", bits)
			if signed {
				name = fmt.Sprintf("int%d", bits)
			}
			t.Run(name, func(t *testing.T) {
				power := bits
				if signed {
					power--
				}
				limit := new(big.Int).Lsh(big.NewInt(1), uint(power))
				max := new(big.Int).Sub(new(big.Int).Set(limit), big.NewInt(1)).String()
				min := "0"
				if signed {
					min = new(big.Int).Neg(limit).String()
				}
				checks := fmt.Sprintf(`assert(parseInteger<%s>(%q).ok);assert(parseInteger<%s>(%q).ok);assert(parseInteger<%s>("+00042").value==42);`, name, max, name, min, name)
				checks += fmt.Sprintf(`assert(formatInteger(parseInteger<%s>(%q).value)==%q);assert(formatInteger(parseInteger<%s>(%q).value)==%q);`, name, max, max, name, min, min)
				invalid := []string{"", " ", " 1", "1 ", "1.0", "0x10", "1_0", "+", "-", "--1", "+-1", "++1", "1\x00", "\xff", "１２", max + "0"}
				if signed {
					invalid = append(invalid, min+"0")
				}
				for _, bad := range invalid {
					var err error
					if signed {
						_, err = strconv.ParseInt(bad, 10, bits)
					} else {
						_, err = strconv.ParseUint(bad, 10, bits)
					}
					if err == nil {
						t.Fatalf("oracle accepted invalid fixture %q", bad)
					}
					checks += fmt.Sprintf(`{const bad=parseInteger<%s>(%q);assert(!bad.ok);assert(bad.value==0);}`, name, bad)
				}
				checks += fmt.Sprintf(`assert(parseInteger<%s>("-0").ok==%t);`, name, signed)
				checks += fmt.Sprintf(`{const invalid=parseInteger<%s>(text+"x");assert(!invalid.ok);assert(invalid.value==0);}`, name)
				source := fmt.Sprintf(`function Evaluate(x:int64):int64{const value=%s(x);const text=formatInteger(value);const parsed=parseInteger<%s>(text);assert(parsed.ok);assert(parsed.value==value);%s let sum=0;for(let i=0;i<len(text);i++){sum+=int64(text[i]);}return sum+int64(parsed.value);}function result():int64{return Evaluate(5);}`, name, name, checks)
				checkScalarLoopDifferential(t, source, func(x int64) int64 {
					var value int64
					var text string
					if signed {
						value = x
						if bits < 64 {
							value = x << (64 - bits) >> (64 - bits)
						}
						text = strconv.FormatInt(value, 10)
						parsed, e := strconv.ParseInt(text, 10, bits)
						if e != nil || parsed != value {
							t.Fatal("oracle parse failure")
						}
					} else {
						v := uint64(x)
						if bits < 64 {
							v &= (uint64(1) << bits) - 1
						}
						value = int64(v)
						text = strconv.FormatUint(v, 10)
						parsed, e := strconv.ParseUint(text, 10, bits)
						if e != nil || parsed != v {
							t.Fatal("oracle parse failure")
						}
					}
					for i := 0; i < len(text); i++ {
						value += int64(text[i])
					}
					return value
				})
			})
		}
	}
}

const stringIntegerSource = `function Evaluate(x:int64):int64{
 const texts=map([x,x],(v:int64):string=>formatInteger(v));
 const parsed=map(texts,(s:string):{ok:boolean,value:int64}=>parseInteger<int64>(s));
 assert(parsed[0].ok);assert(parsed[1].ok);return parsed[0].value;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendStringIntegerComposition(t *testing.T) {
	checkScalarLoopDifferential(t, stringIntegerSource, func(x int64) int64 { return x })
}

func TestCPPFrontendStringIntegerRejections(t *testing.T) {
	for _, body := range []string{`formatInteger(true);`, `formatInteger("1");`, `formatInteger();`, `formatInteger(1,2,3);`, `parseInteger<boolean>("1");`, `parseInteger<string>("1");`, `parseInteger<int64>(1);`, `parseInteger<int8>("1","2");`} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted %s", body)
		}
	}
}

func TestCPPFrontendStringIntegerSingleEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function Source():int64{return 1;}function Text():string{return "2";}function result():int64{return len(formatInteger(Source()))+parseInteger<int64>(Text()).value;}`)
	if e != nil || strings.Count(string(out), `"op":"call"`) != 2 {
		t.Fatalf("duplicate conversion operand: %v %s", e, d)
	}
}
