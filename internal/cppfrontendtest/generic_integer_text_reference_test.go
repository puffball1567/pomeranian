package cppfrontendtest

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

type integerTextParseInput struct {
	text string
	base int
}

func genericIntegerTextParseInputs() []integerTextParseInput {
	var rows []integerTextParseInput
	for base := 2; base <= 36; base++ {
		texts := []string{"", " ", " 1", "1 ", "+", "-", "--1", "+-1", "-+1", "++1", "\x00", "1\x00", "1\x00x", "1_0", "0x10", "0b10", "1.0", "１２", "\xff", "0", "-0", "+0", "0000", "+0000", "0001", "A", "a", "Z", "z", "z0", strings.Repeat("z", 256)}
		for _, width := range []int{8, 16, 32, 64} {
			for _, signed := range []bool{true, false} {
				power := width
				if signed {
					power--
				}
				upper := new(big.Int).Lsh(big.NewInt(1), uint(power))
				lower := new(big.Int)
				if signed {
					lower.Neg(upper)
				}
				for _, n := range []*big.Int{new(big.Int).Sub(lower, big.NewInt(1)), lower, new(big.Int).Sub(upper, big.NewInt(1)), upper} {
					text := n.Text(base)
					texts = append(texts, text, strings.ToUpper(text))
					if n.Sign() >= 0 {
						texts = append(texts, "+"+text)
					}
				}
			}
		}
		seen := map[string]bool{}
		for _, s := range texts {
			if !seen[s] {
				seen[s] = true
				rows = append(rows, integerTextParseInput{s, base})
			}
		}
	}
	return rows
}

func handwrittenIntegerTextParse(text string, base, width int, signed bool) (bool, uint64) {
	if signed {
		v, err := strconv.ParseInt(text, base, width)
		if err != nil {
			return false, 0
		}
		return true, uint64(v)
	}
	// The language permits one leading plus for unsigned values. ParseUint
	// supplies independent digit/range checking after that explicit grammar step.
	if strings.HasPrefix(text, "+") {
		text = text[1:]
		if strings.HasPrefix(text, "+") {
			return false, 0
		}
	}
	v, err := strconv.ParseUint(text, base, width)
	if err != nil {
		return false, 0
	}
	return true, v
}

func handwrittenIntegerTextFormat[T fixedInteger](out *strings.Builder, seed uint64, base int) {
	value := T(seed)
	signed := ^T(0) < T(0)
	text := strconv.FormatUint(uint64(value), base)
	decimal := strconv.FormatUint(uint64(value), 10)
	if signed {
		text = strconv.FormatInt(int64(value), base)
		decimal = strconv.FormatInt(int64(value), 10)
	}
	for i := 0; i < 8; i++ {
		fmt.Fprint(out, collectionToken(text).token, " ")
	}
	fmt.Fprint(out, collectionToken(decimal).token, " ")
	for i := 0; i < 10; i++ {
		fmt.Fprint(out, uint64(value), " ")
	}
	for i := 0; i < 9; i++ {
		fmt.Fprint(out, 1, " ")
	}
}

func genericIntegerTextFormatExpected(seed uint64, base int) string {
	var out strings.Builder
	handwrittenIntegerTextFormat[int8](&out, seed, base)
	handwrittenIntegerTextFormat[int16](&out, seed, base)
	handwrittenIntegerTextFormat[int32](&out, seed, base)
	handwrittenIntegerTextFormat[int64](&out, seed, base)
	handwrittenIntegerTextFormat[uint8](&out, seed, base)
	handwrittenIntegerTextFormat[uint16](&out, seed, base)
	handwrittenIntegerTextFormat[uint32](&out, seed, base)
	handwrittenIntegerTextFormat[uint64](&out, seed, base)
	out.WriteString("42\n")
	return out.String()
}

func genericIntegerTextParseExpected(row integerTextParseInput) string {
	var out strings.Builder
	for _, signed := range []bool{true, false} {
		for _, width := range []int{8, 16, 32, 64} {
			ok, value := handwrittenIntegerTextParse(row.text, row.base, width, signed)
			for i := 0; i < 8; i++ {
				fmt.Fprint(&out, value, " ")
			}
			fallback := uint64(77)
			if ok {
				fallback = value
			}
			fmt.Fprint(&out, fallback, " ")
			for i := 0; i < 8; i++ {
				fmt.Fprint(&out, boolDigit(ok), " ")
			}
		}
	}
	out.WriteString("42\n")
	return out.String()
}
