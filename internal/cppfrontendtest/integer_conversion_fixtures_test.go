package cppfrontendtest

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

func integerConversionFiles() map[string]string {
	var s strings.Builder
	s.WriteString(`function Checked<To extends integer,From extends integer>(value:From):{ok:boolean,value:To}{return tryInteger<To>(value);}function Saturated<To extends integer,From extends integer>(value:From):To{return saturatingInteger<To>(value);}`)
	for _, from := range collectionFixtures()[:8] {
		for _, to := range collectionFixtures()[:8] {
			fmt.Fprintf(&s, `function Run%sTo%s(x:uint64):{ok:boolean,value:%s,sat:%s,gOK:boolean,gValue:%s,gSat:%s}{const input=%s(x);const result=tryInteger<%s>(input);const generic=Checked<%s,%s>(input);return {ok:result.ok,value:result.value,sat:saturatingInteger<%s>(input),gOK:generic.ok,gValue:generic.value,gSat:Saturated<%s,%s>(input)};}`, from.name, to.name, to.name, to.name, to.name, to.name, from.name, to.name, to.name, from.name, to.name, to.name, from.name)
		}
	}
	s.WriteString(`function result():int64{return 0;}`)
	return map[string]string{"main.kirsrc": s.String()}
}

func integerConversionExpected(seed uint64, fromIndex, toIndex int) []string {
	widths := []uint{8, 16, 32, 64}
	fromBits, toBits := widths[fromIndex%4], widths[toIndex%4]
	mod := new(big.Int).Lsh(big.NewInt(1), fromBits)
	value := new(big.Int).Mod(new(big.Int).SetUint64(seed), mod)
	if fromIndex < 4 {
		half := new(big.Int).Rsh(new(big.Int).Set(mod), 1)
		if value.Cmp(half) >= 0 {
			value.Sub(value, mod)
		}
	}
	limit := new(big.Int).Lsh(big.NewInt(1), toBits)
	minimum := new(big.Int)
	if toIndex < 4 {
		limit.Rsh(limit, 1)
		minimum.Neg(limit)
	}
	maximum := new(big.Int).Sub(limit, big.NewInt(1))
	checked := new(big.Int).Set(value)
	sat := new(big.Int).Set(value)
	flag := "1"
	if value.Cmp(minimum) < 0 {
		flag = "0"
		checked.SetInt64(0)
		sat.Set(minimum)
	} else if value.Cmp(maximum) > 0 {
		flag = "0"
		checked.SetInt64(0)
		sat.Set(maximum)
	}
	token := func(v *big.Int) string {
		if toIndex < 4 {
			return strconv.FormatUint(uint64(v.Int64()), 10)
		}
		return strconv.FormatUint(v.Uint64(), 10)
	}
	return []string{flag, token(checked), token(sat), flag, token(checked), token(sat)}
}
