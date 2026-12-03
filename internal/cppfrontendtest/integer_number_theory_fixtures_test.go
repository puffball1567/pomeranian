package cppfrontendtest

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

var integerNumberTheoryFields = []string{"middle", "gOK", "g", "lOK", "l"}

const integerNumberTheoryBody = `const g=tryGcd(a,b);const l=tryLcm(a,b);return {middle:midpoint(a,b),gOK:g.ok,g:g.value,lOK:l.ok,l:l.value};`

func integerNumberTheoryShape(typ string) string {
	return `{middle:` + typ + `,gOK:boolean,g:` + typ + `,lOK:boolean,l:` + typ + `}`
}
func integerNumberTheoryFiles() map[string]string {
	var s strings.Builder
	fmt.Fprintf(&s, `function Generic<T extends integer>(a:T,b:T):%s{%s}`, integerNumberTheoryShape("T"), integerNumberTheoryBody)
	for _, f := range collectionFixtures()[:8] {
		shape := integerNumberTheoryShape(f.name)
		fmt.Fprintf(&s, `function Direct%s(a:%s,b:%s):%s{%s}function Run%s(x:uint64,y:uint64):{direct:%s,generic:%s}{const a=%s(x);const b=%s(y);return {direct:Direct%s(a,b),generic:Generic(a,b)};}`, f.name, f.name, f.name, shape, integerNumberTheoryBody, f.name, shape, shape, f.name, f.name, f.name)
	}
	s.WriteString(`function result():int64{return 0;}`)
	return map[string]string{"main.kirsrc": s.String()}
}

func integerNumberTheoryInputs() [][2]uint64 {
	rows := integerSafeWideInputs()
	seen := map[[2]uint64]bool{}
	for _, r := range rows {
		seen[r] = true
	}
	a, b := uint64(1), uint64(1)
	for {
		for _, r := range [][2]uint64{{a, b}, {b, a}} {
			if !seen[r] {
				rows = append(rows, r)
				seen[r] = true
			}
		}
		if ^uint64(0)-b < a {
			break
		}
		a, b = b, a+b
	}
	return rows
}

func integerNumberTheoryExpected(x, y uint64, bits uint, signed bool) []string {
	mod := new(big.Int).Lsh(big.NewInt(1), bits)
	limit := new(big.Int).Set(mod)
	if signed {
		limit.Rsh(limit, 1)
	}
	maximum := new(big.Int).Sub(limit, big.NewInt(1))
	decode := func(v uint64) *big.Int {
		r := new(big.Int).Mod(new(big.Int).SetUint64(v), mod)
		if signed && r.Cmp(limit) >= 0 {
			r.Sub(r, mod)
		}
		return r
	}
	a, b := decode(x), decode(y)
	// Round the half-difference toward zero, then add the first endpoint.
	middle := new(big.Int).Sub(b, a)
	middle.Quo(middle, big.NewInt(2))
	middle.Add(middle, a)
	g := new(big.Int).GCD(nil, nil, a, b)
	l := new(big.Int)
	if g.Sign() != 0 {
		l.Mul(a, b)
		l.Abs(l)
		l.Quo(l, g)
	}
	token := func(r *big.Int) string {
		if signed {
			return strconv.FormatUint(uint64(r.Int64()), 10)
		}
		return strconv.FormatUint(r.Uint64(), 10)
	}
	out := []string{token(middle)}
	for _, r := range []*big.Int{g, l} {
		flag := "1"
		if r.Cmp(maximum) > 0 {
			flag = "0"
			r = new(big.Int)
		}
		out = append(out, flag, token(r))
	}
	return out
}
