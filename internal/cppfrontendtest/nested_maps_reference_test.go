package cppfrontendtest

import (
	"fmt"
	"strings"
)

type nestedMapReferencePacket struct {
	history []map[string]collectionValue
	table   map[string][]collectionValue
	value   collectionValue
}

func copyNestedMapLeaf(m map[string]collectionValue) map[string]collectionValue {
	copy := map[string]collectionValue{}
	for k, v := range m {
		copy[k] = v
	}
	return copy
}
func copyNestedMapPacket(p nestedMapReferencePacket) nestedMapReferencePacket {
	out := nestedMapReferencePacket{table: map[string][]collectionValue{}, value: p.value}
	for _, row := range p.history {
		out.history = append(out.history, copyNestedMapLeaf(row))
	}
	for k, row := range p.table {
		out.table[k] = append([]collectionValue(nil), row...)
	}
	return out
}
func writeNestedMapLeaf(out *strings.Builder, m map[string]collectionValue, zero collectionValue) {
	v, ok := m["leaf"]
	if !ok {
		v = zero
	}
	fmt.Fprint(out, len(m), " ", boolDigit(ok), " ", v.token, " ")
}
func writeNestedMapPacket(out *strings.Builder, p nestedMapReferencePacket, zero collectionValue) {
	fmt.Fprint(out, len(p.history), " ")
	for _, row := range p.history {
		writeNestedMapLeaf(out, row, zero)
	}
	row, ok := p.table["row"]
	fmt.Fprint(out, len(p.table), " ", boolDigit(ok), " ")
	writeCollection(out, row)
	out.WriteString(p.value.token)
	out.WriteByte(' ')
}
func nestedMapExpected(f collectionFixture, x, y uint64, flag bool) string {
	a, b := f.values(x)[0], f.values(y)[0]
	zero := checkedFixedDefault(a)
	leafA, leafB := map[string]collectionValue{"leaf": a}, map[string]collectionValue{"leaf": b}
	p := nestedMapReferencePacket{[]map[string]collectionValue{leafA, leafB}, map[string][]collectionValue{"row": {a, b}}, a}
	copied := copyNestedMapPacket(p)
	changed := copyNestedMapPacket(copied)
	changed.history[0]["leaf"] = b
	changed.table["row"][0] = b
	changed.value = b
	missing := nestedMapReferencePacket{nil, nil, zero}
	var out strings.Builder
	fmt.Fprint(&out, "5 ")
	for _, v := range []nestedMapReferencePacket{p, copied, changed, copyNestedMapPacket(p), missing} {
		writeNestedMapPacket(&out, v, zero)
	}
	flattened := []map[string]collectionValue{leafA, leafB, leafA}
	mapped := []map[string]collectionValue{}
	selected := []map[string]collectionValue{}
	doubled := []map[string]collectionValue{}
	reduced := map[string]collectionValue{}
	for i, row := range flattened {
		mapped = append(mapped, copyNestedMapLeaf(row))
		if i%2 == 0 {
			selected = append(selected, copyNestedMapLeaf(row))
		}
		doubled = append(doubled, copyNestedMapLeaf(row), copyNestedMapLeaf(row))
		for k, v := range row {
			reduced[k] = v
		}
	}
	joined := append(append([]map[string]collectionValue(nil), flattened...), leafB)
	for _, rows := range [][]map[string]collectionValue{flattened, mapped, selected, doubled, flattened, joined, nil} {
		fmt.Fprint(&out, len(rows), " ")
		for _, row := range rows {
			writeNestedMapLeaf(&out, row, zero)
		}
	}
	picked := map[string]collectionValue{}
	if flag {
		picked = copyNestedMapLeaf(leafA)
	}
	for _, row := range []map[string]collectionValue{leafA, nil, reduced, leafB, leafA, picked, leafB, leafB, nil} {
		writeNestedMapLeaf(&out, row, zero)
	}
	for _, tree := range []map[string]map[string]collectionValue{{"inside": leafA}, {"inside": leafB}} {
		row, ok := tree["inside"]
		fmt.Fprint(&out, len(tree), " ", boolDigit(ok), " ")
		writeNestedMapLeaf(&out, row, zero)
	}
	fmt.Fprint(&out, "0 1 0 1 0 0 ")
	return out.String()
}
