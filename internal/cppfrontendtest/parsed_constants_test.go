package cppfrontendtest

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"testing"
)

func TestCPPFrontendParsedConstantsDifferential(t *testing.T) {
	var cases []resultConstantCase
	for _, width := range []uint{8, 16, 32, 64} {
		for _, signed := range []bool{false, true} {
			typ := fmt.Sprintf("uint%d", width)
			bits := width
			if signed {
				typ = fmt.Sprintf("int%d", width)
				bits--
			}
			limit := new(big.Int).Lsh(big.NewInt(1), bits)
			maximum := new(big.Int).Sub(new(big.Int).Set(limit), big.NewInt(1)).String()
			minimum := "0"
			if signed {
				minimum = new(big.Int).Neg(limit).String()
			}
			inputs := []struct {
				text string
				base int
			}{{maximum, 10}, {minimum, 10}, {maximum + "0", 10}, {"+00042", 10}, {"-0", 10}, {"+-1", 10}, {"", 10}, {"1 ", 10}, {"1\x00", 10}, {"0x10", 16}, {"7F", 16}, {"101", 2}, {"z", 36}, {"-1", 10}}
			for _, input := range inputs {
				text := input.text
				number := "0"
				var err error
				if signed {
					var n int64
					n, err = strconv.ParseInt(text, input.base, int(width))
					if err == nil {
						number = strconv.FormatInt(n, 10)
					}
				} else {
					// Source parsing permits one leading plus for unsigned integers.
					if strings.HasPrefix(text, "+") {
						text = text[1:]
					}
					var n uint64
					n, err = strconv.ParseUint(text, input.base, int(width))
					if err == nil {
						number = strconv.FormatUint(n, 10)
					}
				}
				cases = append(cases, resultConstantCase{fmt.Sprintf("{ok:boolean;value:%s}", typ), fmt.Sprintf("parseInteger<%s>(%q,%d)", typ, input.text, input.base), "ok", fmt.Sprintf("%t|%s", err == nil, number)})
			}
		}
	}
	checkResultConstants(t, cases)
}
