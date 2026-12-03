package cppfrontendtest

import (
	"cmp"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

var dynamicSortKeyTypes = []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64", "boolean", "string"}

func dynamicSortSource() string {
	var out strings.Builder
	out.WriteString(dynamicCollectionSource())
	for _, f := range collectionFixtures() {
		compare := "return a<b?-1:(a>b?1:0);"
		if f.name == "boolean" {
			compare = "return a==b?0:(a?1:-1);"
		}
		if f.name == "float32" || f.name == "float64" {
			compare = "if(isNaN(a)){return isNaN(b)?0:1;}if(isNaN(b)){return -1;}" + compare
		}
		fmt.Fprintf(&out, "function Compare%s(a:%s,b:%s):int8{%s}\n", f.name, f.name, f.name, compare)
		fmt.Fprintf(&out, `
function Asc%[1]s(xs:Array<%[1]s>):Array<%[1]s>{return toSorted(xs,Compare%[1]s);}
function Desc%[1]s(xs:Array<%[1]s>):Array<%[1]s>{const reverse=true;return toSorted(xs,(a:%[1]s,b:%[1]s):int16=>reverse?-int16(Compare%[1]s(a,b)):int16(Compare%[1]s(a,b)));}
function Ties%[1]s(xs:Array<%[1]s>):Array<%[1]s>{return toSorted(xs,(a:%[1]s,b:%[1]s):int32=>0);}
function Right%[1]s(xs:Array<%[1]s>):Array<%[1]s>{return toSorted(xs,(a:%[1]s,b:%[1]s):int64=>1);}
`, f.name)
		for _, key := range dynamicSortKeyTypes {
			expr := key + "(basis+uint64(i)*uint64(17))"
			if key == "boolean" {
				expr = "(basis+uint64(i)*uint64(17))%uint64(3)==uint64(0)"
			}
			if key == "string" {
				expr = `formatInteger((basis+uint64(i)*uint64(17))%uint64(7))+suffix`
			}
			fmt.Fprintf(&out, "function Key%s%s(xs:Array<%s>,seed:uint64):Array<%s>{const basis=seed;const suffix=\"\\0🐱owned-key-012345678901234567890\";return toSortedBy(xs,(v:%s,i:int64):%s=>%s);}\n", f.name, key, f.name, f.name, f.name, key, expr)
		}
		key, expr := f.name, "v"
		if f.name == "float32" {
			key, expr = "uint32", "bitCast<uint32>(v)"
		}
		if f.name == "float64" {
			key, expr = "uint64", "bitCast<uint64>(v)"
		}
		fmt.Fprintf(&out, "function ValueKey%s(xs:Array<%s>):Array<%s>{return toSortedBy(xs,(v:%s):%s=>%s);}\n", f.name, f.name, f.name, f.name, key, expr)
	}
	return out.String()
}

func dynamicSortCompare(a, b any) int {
	switch v := a.(type) {
	case int8:
		return cmp.Compare(v, b.(int8))
	case int16:
		return cmp.Compare(v, b.(int16))
	case int32:
		return cmp.Compare(v, b.(int32))
	case int64:
		return cmp.Compare(v, b.(int64))
	case uint8:
		return cmp.Compare(v, b.(uint8))
	case uint16:
		return cmp.Compare(v, b.(uint16))
	case uint32:
		return cmp.Compare(v, b.(uint32))
	case uint64:
		return cmp.Compare(v, b.(uint64))
	case string:
		return cmp.Compare(v, b.(string))
	case bool:
		if v == b.(bool) {
			return 0
		}
		if v {
			return 1
		}
		return -1
	case float32:
		w := b.(float32)
		if math.IsNaN(float64(v)) {
			if math.IsNaN(float64(w)) {
				return 0
			}
			return 1
		}
		if math.IsNaN(float64(w)) {
			return -1
		}
		return cmp.Compare(v, w)
	case float64:
		w := b.(float64)
		if math.IsNaN(v) {
			if math.IsNaN(w) {
				return 0
			}
			return 1
		}
		if math.IsNaN(w) {
			return -1
		}
		return cmp.Compare(v, w)
	}
	panic("unsupported sort oracle type")
}

func dynamicSortKey(typ string, seed uint64, i int) any {
	x := seed + uint64(i)*17
	switch typ {
	case "int8":
		return int8(x)
	case "int16":
		return int16(x)
	case "int32":
		return int32(x)
	case "int64":
		return int64(x)
	case "uint8":
		return uint8(x)
	case "uint16":
		return uint16(x)
	case "uint32":
		return uint32(x)
	case "uint64":
		return x
	case "boolean":
		return x%3 == 0
	case "string":
		return strconv.FormatUint(x%7, 10) + "\x00🐱owned-key-012345678901234567890"
	}
	panic("unsupported sort key")
}

func dynamicSortReference(values []collectionValue, key func(int, collectionValue) any) []collectionValue {
	type keyed struct {
		value collectionValue
		key   any
	}
	rows := make([]keyed, len(values))
	for i, v := range values {
		rows[i] = keyed{v, key(i, v)}
	}
	sort.SliceStable(rows, func(i, j int) bool { return dynamicSortCompare(rows[i].key, rows[j].key) < 0 })
	out := make([]collectionValue, len(rows))
	for i, v := range rows {
		out[i] = v.value
	}
	return out
}

func dynamicSortInputs() []collectionInput {
	seen := map[[2]uint64]bool{}
	var out []collectionInput
	for _, row := range genericLoopInputs() {
		key := [2]uint64{row.seed, uint64(row.n)}
		if !seen[key] {
			seen[key] = true
			out = append(out, row)
		}
	}
	return out
}

func dynamicSortExpected(row collectionInput) string {
	var out strings.Builder
	for _, f := range collectionFixtures() {
		values := f.values(row.seed)[:int(row.n)]
		asc := dynamicSortReference(values, func(_ int, v collectionValue) any { return v.value })
		desc := handwrittenGenericCopy(values)
		sort.SliceStable(desc, func(i, j int) bool { return dynamicSortCompare(desc[i].value, desc[j].value) > 0 })
		right := handwrittenGenericCopy(values)
		for i, j := 0, len(right)-1; i < j; i, j = i+1, j-1 {
			right[i], right[j] = right[j], right[i]
		}
		for _, result := range [][]collectionValue{asc, desc, values, right} {
			writeCollection(&out, result)
		}
		for _, key := range dynamicSortKeyTypes {
			writeCollection(&out, dynamicSortReference(values, func(i int, _ collectionValue) any { return dynamicSortKey(key, row.seed, i) }))
		}
		writeCollection(&out, dynamicSortReference(values, func(_ int, v collectionValue) any {
			switch x := v.value.(type) {
			case float32:
				return math.Float32bits(x)
			case float64:
				return math.Float64bits(x)
			default:
				return x
			}
		}))
		writeCollection(&out, values)
	}
	out.WriteByte('\n')
	return out.String()
}
