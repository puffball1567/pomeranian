package cppfrontendtest

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

var integerAlignmentFields = []string{"ceilOK", "ceil", "upOK", "up", "downOK", "down", "aligned"}

const integerAlignmentBody = `const c=tryBitCeil(n);const up=tryAlignUp(n,a);const down=tryAlignDown(n,a);return {ceilOK:c.ok,ceil:c.value,upOK:up.ok,up:up.value,downOK:down.ok,down:down.value,aligned:isAligned(n,a)};`

func integerAlignmentShape(typ string) string {
	return `{ceilOK:boolean,ceil:` + typ + `,upOK:boolean,up:` + typ + `,downOK:boolean,down:` + typ + `,aligned:boolean}`
}
func integerAlignmentFiles() map[string]string {
	var s strings.Builder
	fmt.Fprintf(&s, `function Generic<T extends unsignedInteger>(n:T,a:T):%s{%s}`, integerAlignmentShape("T"), integerAlignmentBody)
	for _, f := range collectionFixtures()[4:8] {
		shape := integerAlignmentShape(f.name)
		fmt.Fprintf(&s, `function Direct%s(n:%s,a:%s):%s{%s}function Run%s(x:uint64,y:uint64):{direct:%s,generic:%s}{const n=%s(x);const a=%s(y);return {direct:Direct%s(n,a),generic:Generic(n,a)};}`, f.name, f.name, f.name, shape, integerAlignmentBody, f.name, shape, shape, f.name, f.name, f.name)
	}
	s.WriteString(`function result():int64{return 0;}`)
	return map[string]string{"main.kirsrc": s.String()}
}

func integerAlignmentInputs() [][2]uint64 {
	rows := integerSafeWideInputs()
	seen := map[[2]uint64]bool{}
	for _, r := range rows {
		seen[r] = true
	}
	for _, bits := range []uint{8, 16, 32, 64} {
		maximum := ^uint64(0)
		if bits < 64 {
			maximum = (uint64(1) << bits) - 1
		}
		for shift := uint(0); shift < bits; shift++ {
			a := uint64(1) << shift
			for _, n := range []uint64{0, 1, a - 1, a, a + 1, maximum - a, maximum - (a - 1), maximum - 1, maximum} {
				r := [2]uint64{n, a}
				if !seen[r] {
					seen[r] = true
					rows = append(rows, r)
				}
			}
		}
	}
	return rows
}

func integerAlignmentExpected(x, y uint64, bits uint) []string {
	mod := new(big.Int).Lsh(big.NewInt(1), bits)
	maximum := new(big.Int).Sub(mod, big.NewInt(1))
	n := new(big.Int).Mod(new(big.Int).SetUint64(x), mod)
	a := new(big.Int).Mod(new(big.Int).SetUint64(y), mod)
	ceil := big.NewInt(1)
	for ceil.Cmp(n) < 0 {
		ceil.Lsh(ceil, 1)
	}
	ceilOK := "1"
	if ceil.Cmp(maximum) > 0 {
		ceilOK = "0"
		ceil.SetInt64(0)
	}
	out := []string{ceilOK, strconv.FormatUint(ceil.Uint64(), 10)}
	valid := a.Sign() != 0
	if valid {
		power := new(big.Int).Lsh(big.NewInt(1), uint(a.BitLen()-1))
		valid = power.Cmp(a) == 0
	}
	if !valid {
		return append(out, "0", "0", "0", "0", "0")
	}
	quotient, remainder := new(big.Int), new(big.Int)
	quotient.QuoRem(n, a, remainder)
	down := new(big.Int).Mul(quotient, a)
	up := new(big.Int).Set(down)
	if remainder.Sign() != 0 {
		up.Add(up, a)
	}
	upOK := "1"
	if up.Cmp(maximum) > 0 {
		upOK = "0"
		up.SetInt64(0)
	}
	aligned := "0"
	if remainder.Sign() == 0 {
		aligned = "1"
	}
	return append(out, upOK, strconv.FormatUint(up.Uint64(), 10), "1", strconv.FormatUint(down.Uint64(), 10), aligned)
}
