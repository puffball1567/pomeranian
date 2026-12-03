package cppfrontendtest

import (
	"fmt"
	"math/big"
	"testing"
)

func TestCPPFrontendCheckedConstantsDifferential(t *testing.T) {
	var cases []resultConstantCase
	for _, width := range []uint{8, 16, 32, 64} {
		for _, signed := range []bool{false, true} {
			typ := fmt.Sprintf("uint%d", width)
			mod := new(big.Int).Lsh(big.NewInt(1), width)
			limit := new(big.Int).Set(mod)
			minimum := new(big.Int)
			if signed {
				typ = fmt.Sprintf("int%d", width)
				limit.Rsh(limit, 1)
				minimum.Neg(limit)
			}
			maximum := new(big.Int).Sub(limit, big.NewInt(1))
			pairs := [][2]string{{maximum.String(), "1"}, {"0", maximum.String()}, {maximum.String(), maximum.String()}, {"128", "2"}, {"0", "0"}}
			if signed {
				pairs = [][2]string{{maximum.String(), "1"}, {minimum.String(), "-1"}, {minimum.String(), minimum.String()}, {maximum.String(), maximum.String()}, {"0", minimum.String()}}
			}
			for _, op := range []string{"checkedAdd", "checkedSub", "checkedMul"} {
				for _, pair := range pairs {
					a, _ := new(big.Int).SetString(pair[0], 10)
					b, _ := new(big.Int).SetString(pair[1], 10)
					value := new(big.Int)
					switch op {
					case "checkedAdd":
						value.Add(a, b)
					case "checkedSub":
						value.Sub(a, b)
					case "checkedMul":
						value.Mul(a, b)
					}
					overflow := value.Cmp(minimum) < 0 || value.Cmp(maximum) > 0
					value.Mod(value, mod)
					if signed && value.Cmp(limit) >= 0 {
						value.Sub(value, mod)
					}
					cases = append(cases, resultConstantCase{fmt.Sprintf("{overflow:boolean;value:%s}", typ), fmt.Sprintf("%s(%s(%s),%s(%s))", op, typ, pair[0], typ, pair[1]), "overflow", fmt.Sprintf("%t|%s", overflow, value)})
				}
			}
		}
	}
	checkResultConstants(t, cases)
}
