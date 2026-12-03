package cppfrontendtest

import (
	"fmt"
	"strings"
)

type mapValueReferencePacket struct {
	items, pair []collectionValue
	value       collectionValue
	present     bool
}

func copyMapValuePacket(p mapValueReferencePacket) mapValueReferencePacket {
	p.items = append([]collectionValue(nil), p.items...)
	p.pair = append([]collectionValue(nil), p.pair...)
	return p
}
func copyMapValueTable(input map[string]mapValueReferencePacket) map[string]mapValueReferencePacket {
	result := map[string]mapValueReferencePacket{}
	for k, p := range input {
		result[k] = copyMapValuePacket(p)
	}
	return result
}
func mapValueExpected(f collectionFixture, x, y uint64, flag bool) string {
	a, b := f.values(x)[0], f.values(y)[0]
	zero := checkedFixedDefault(a)
	empty := mapValueReferencePacket{nil, []collectionValue{zero, zero}, zero, false}
	first := mapValueReferencePacket{[]collectionValue{a, b}, []collectionValue{a, b}, a, flag}
	second := mapValueReferencePacket{[]collectionValue{b}, []collectionValue{b, a}, b, false}
	table := map[string]mapValueReferencePacket{"alpha": copyMapValuePacket(first)}
	saved := copyMapValueTable(table)
	table["beta\x00🐱"] = copyMapValuePacket(second)
	get := func(m map[string]mapValueReferencePacket, k string) mapValueReferencePacket {
		if p, ok := m[k]; ok {
			return copyMapValuePacket(p)
		}
		return copyMapValuePacket(empty)
	}
	local := get(table, "alpha")
	local.items[0] = b
	local.pair[0] = b
	local.value = b
	local.present = false
	replaced := copyMapValueTable(table)
	replaced["alpha"] = copyMapValuePacket(second)
	deleted := copyMapValueTable(replaced)
	delete(deleted, "beta\x00🐱")
	bulk := map[string]mapValueReferencePacket{}
	for i, k := range []string{"alpha", "beta\x00🐱", "alpha"} {
		bulk[k] = copyMapValuePacket([]mapValueReferencePacket{first, second, second}[i])
	}
	reconstructed := copyMapValueTable(table)
	constructed := copyMapValueTable(reconstructed)
	merged := copyMapValueTable(saved)
	for k, v := range bulk {
		merged[k] = copyMapValuePacket(v)
	}
	packets := []mapValueReferencePacket{first, get(table, "alpha"), local, get(saved, "alpha"), get(replaced, "alpha"), get(deleted, "beta\x00🐱"), get(reconstructed, "alpha"), get(constructed, "beta\x00🐱"), get(merged, "alpha"), get(bulk, "alpha"), empty, get(saved, "alpha")}
	var out strings.Builder
	for _, p := range packets {
		writeCollection(&out, p.items)
		writeCollection(&out, p.pair)
		out.WriteString(p.value.token)
		fmt.Fprint(&out, " ", boolDigit(p.present), " ")
	}
	for _, r := range [][]collectionValue{{a, b}, {b, b}, nil, {a, b}, {a, b}, {b, b}, {zero, zero}} {
		writeCollection(&out, r)
	}
	fmt.Fprint(&out, "1 1 0 0 0 1 ", len(saved), " ", len(table), " ", len(replaced), " ", len(deleted), " ", len(table), " ", len(table), " ", len(reconstructed), " 0 ", b.token, " ")
	return out.String()
}
func mapValueKeysExpected(k collectionFixture, seed uint64, n uint32) string {
	keys := k.values(seed)
	data := [][]string{{"first\x00🐱-owned-012345678901234567890"}, nil, {"last-owned-012345678901234567890"}, {"a", "b"}, {"tail"}}
	table := map[any][]string{}
	for i := 0; i < int(n%6); i++ {
		table[keys[i].value] = append([]string(nil), data[i]...)
	}
	var out strings.Builder
	var flags []bool
	for _, key := range keys {
		v, ok := table[key.value]
		var row []collectionValue
		for _, word := range v {
			row = append(row, collectionToken(word))
		}
		writeCollection(&out, row)
		flags = append(flags, ok)
	}
	for _, v := range flags {
		fmt.Fprint(&out, boolDigit(v), " ")
	}
	fmt.Fprint(&out, len(table), " ", len(table), " ", len(table), " ")
	for _, v := range []int64{int64(seed) + 1, int64(seed) - 1, int64(seed)} {
		out.WriteString(collectionToken(v).token)
		out.WriteByte(' ')
	}
	return out.String()
}
