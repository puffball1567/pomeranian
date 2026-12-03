package cppfrontendtest

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
)

type integerLayoutConstantValue struct {
	expression, typ string
	checked         bool
}

type integerLayoutConstantCase struct {
	input  string
	values []integerLayoutConstantValue
}

type integerLayoutDomain struct {
	name     string
	min, max *big.Int
}

func integerLayoutDomains() []integerLayoutDomain {
	var domains []integerLayoutDomain
	for _, width := range []uint{8, 16, 32, 64} {
		half := new(big.Int).Lsh(big.NewInt(1), width-1)
		limit := new(big.Int).Lsh(big.NewInt(1), width)
		domains = append(domains,
			integerLayoutDomain{fmt.Sprintf("int%d", width), new(big.Int).Neg(half), new(big.Int).Sub(half, big.NewInt(1))},
			integerLayoutDomain{fmt.Sprintf("uint%d", width), big.NewInt(0), new(big.Int).Sub(limit, big.NewInt(1))})
	}
	return domains
}

func constantAlignmentCases() []integerLayoutConstantCase {
	var cases []integerLayoutConstantCase
	for _, width := range []uint{8, 16, 32, 64} {
		typ := fmt.Sprintf("uint%d", width)
		highest := uint64(1) << (width - 1)
		maximum := highest | (highest - 1)
		for _, pair := range [][2]uint64{
			{0, 0}, {0, 1}, {1, 1}, {8, 8}, {9, 8}, {12, 3},
			{highest, highest}, {highest + 1, highest}, {maximum, 2},
			{maximum - 1, 2}, {maximum, maximum},
		} {
			a := fmt.Sprintf("%s(%d)", typ, pair[0])
			args := fmt.Sprintf("%s,%s(%d)", a, typ, pair[1])
			cases = append(cases, integerLayoutConstantCase{
				input: fmt.Sprintf("a %d %d %d", pair[0], pair[1], maximum),
				values: []integerLayoutConstantValue{
					{"tryBitCeil(" + a + ")", typ, true},
					{"tryAlignUp(" + args + ")", typ, true},
					{"tryAlignDown(" + args + ")", typ, true},
					{"isAligned(" + args + ")", "boolean", false},
				},
			})
		}
	}
	return cases
}

func constantIntegerConversionCases() []integerLayoutConstantCase {
	var cases []integerLayoutConstantCase
	domains := integerLayoutDomains()
	one := big.NewInt(1)
	for _, source := range domains {
		for _, target := range domains {
			inputs := []*big.Int{
				source.min, source.max, big.NewInt(0),
				new(big.Int).Sub(target.min, one), target.min, target.max, new(big.Int).Add(target.max, one),
			}
			seen := make(map[string]bool)
			for _, input := range inputs {
				spelling := input.String()
				if seen[spelling] || input.Cmp(source.min) < 0 || input.Cmp(source.max) > 0 {
					continue
				}
				seen[spelling] = true
				arg := fmt.Sprintf("<%s>(%s(%s))", target.name, source.name, spelling)
				cases = append(cases, integerLayoutConstantCase{
					input: fmt.Sprintf("i %s %s %s", target.min, target.max, spelling),
					values: []integerLayoutConstantValue{
						{"tryInteger" + arg, target.name, true},
						{"saturatingInteger" + arg, target.name, false},
					},
				})
			}
		}
	}
	return cases
}

func constantFloatingConversionCases() []integerLayoutConstantCase {
	var cases []integerLayoutConstantCase
	for _, target := range integerLayoutDomains() {
		lower, _ := target.min.Float64()
		next := new(big.Int).Add(target.max, big.NewInt(1))
		upper, _ := next.Float64()
		for _, width := range []uint{32, 64} {
			below, above := math.Nextafter(lower, math.Inf(-1)), math.Nextafter(upper, 0)
			if width == 32 {
				below, above = float64(math.Nextafter32(float32(lower), float32(math.Inf(-1)))), float64(math.Nextafter32(float32(upper), 0))
			}
			for _, value := range []float64{
				math.NaN(), math.Inf(1), math.Inf(-1), math.Copysign(0, -1),
				-0.75, 4.75, below, lower, above, upper,
			} {
				mode, bits := "d", math.Float64bits(value)
				if width == 32 {
					mode, bits = "f", uint64(math.Float32bits(float32(value)))
				}
				spelling := strconv.FormatUint(bits, 10)
				expression := fmt.Sprintf("tryInteger<%s>(bitCast<float%d>(uint%d(%s)))", target.name, width, width, spelling)
				cases = append(cases, integerLayoutConstantCase{
					input:  fmt.Sprintf("%s %s %s %s", mode, target.min, target.max, spelling),
					values: []integerLayoutConstantValue{{expression, target.name, true}},
				})
			}
		}
	}
	return cases
}
