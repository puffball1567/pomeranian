package cppfrontendtest

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

var integerSafeFields = []string{"dOK", "d", "rOK", "r", "nOK", "n", "aOK", "a", "sn", "sa"}

const integerSafeBody = `const d=tryDiv(a,b);const r=tryRem(a,b);const n=tryNeg(a);const magnitude=tryAbs(a);return {dOK:d.ok,d:d.value,rOK:r.ok,r:r.value,nOK:n.ok,n:n.value,aOK:magnitude.ok,a:magnitude.value,sn:saturatingNeg(a),sa:saturatingAbs(a)};`

func integerSafeShape(typ string) string {
	return `{dOK:boolean,d:` + typ + `,rOK:boolean,r:` + typ + `,nOK:boolean,n:` + typ + `,aOK:boolean,a:` + typ + `,sn:` + typ + `,sa:` + typ + `}`
}

func integerSafeFiles() map[string]string {
	var s strings.Builder
	fmt.Fprintf(&s, `function Generic<T extends integer>(a:T,b:T):%s{%s}`, integerSafeShape("T"), integerSafeBody)
	for _, f := range collectionFixtures()[:8] {
		shape := integerSafeShape(f.name)
		fmt.Fprintf(&s, `function Direct%s(a:%s,b:%s):%s{%s}function Run%s(x:uint64,y:uint64):{direct:%s,generic:%s}{const a=%s(x);const b=%s(y);return {direct:Direct%s(a,b),generic:Generic(a,b)};}`, f.name, f.name, f.name, shape, integerSafeBody, f.name, shape, shape, f.name, f.name, f.name)
	}
	s.WriteString(`function result():int64{return 0;}`)
	return map[string]string{"main.kirsrc": s.String()}
}

func integerSafeWideInputs() [][2]uint64 {
	rows := nestedStorageInputs()
	seen := map[[2]uint64]bool{}
	for _, r := range rows {
		seen[r] = true
	}
	seeds := []uint64{0, 1, 2, 3, 127, 128, 129, 255, 256, 32767, 32768, 32769, 65535, 65536, 2147483647, 2147483648, 2147483649, 4294967295, 4294967296, 1<<63 - 1, 1 << 63, 1<<63 + 1, ^uint64(0), ^uint64(0) - 1}
	for _, a := range seeds {
		for _, b := range seeds {
			r := [2]uint64{a, b}
			if !seen[r] {
				rows = append(rows, r)
				seen[r] = true
			}
		}
	}
	return rows
}

// Unbounded mathematical operations determine representability independently
// of the native guards, integer promotions and machine division instructions.
func integerSafeExpected(x, y uint64, bits uint, signed bool) []string {
	mod := new(big.Int).Lsh(big.NewInt(1), bits)
	limit := new(big.Int).Set(mod)
	minimum := new(big.Int)
	if signed {
		limit.Rsh(limit, 1)
		minimum.Neg(limit)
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
	var out []string
	token := func(r *big.Int) string {
		if signed {
			return strconv.FormatUint(uint64(r.Int64()), 10)
		}
		return strconv.FormatUint(r.Uint64(), 10)
	}
	for _, op := range []string{"div", "rem", "neg", "abs"} {
		r := new(big.Int)
		valid := true
		switch op {
		case "div":
			if b.Sign() == 0 {
				valid = false
			} else {
				r.Quo(a, b)
			}
		case "rem":
			if b.Sign() == 0 {
				valid = false
			} else {
				r.Rem(a, b)
			}
		case "neg":
			r.Neg(a)
		case "abs":
			r.Abs(a)
		}
		valid = valid && r.Cmp(minimum) >= 0 && r.Cmp(maximum) <= 0
		flag := "1"
		if !valid {
			flag = "0"
			r.SetInt64(0)
		}
		out = append(out, flag, token(r))
	}
	for _, op := range []string{"neg", "abs"} {
		r := new(big.Int)
		if op == "neg" {
			r.Neg(a)
		} else {
			r.Abs(a)
		}
		if r.Cmp(minimum) < 0 {
			r.Set(minimum)
		}
		if r.Cmp(maximum) > 0 {
			r.Set(maximum)
		}
		out = append(out, token(r))
	}
	return out
}
