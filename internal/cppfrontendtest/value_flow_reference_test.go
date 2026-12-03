package cppfrontendtest

import (
	"fmt"
	"strings"
)

// Function identity is observed by its returned value. Every container stored
// by a lexical Go defer below is explicitly copied at registration.
func valueFlowExpected(f collectionFixture, x, y uint64, flag bool) string {
	a, b := f.values(x)[0], f.values(y)[0]
	zero := checkedFixedDefault(a)
	leafA, leafB := map[string]collectionValue{"leaf": a}, map[string]collectionValue{"leaf": b}
	pick := func(flag bool) map[string]collectionValue {
		if flag {
			return copyNestedMapLeaf(leafA)
		}
		return copyNestedMapLeaf(leafB)
	}
	var out strings.Builder
	record := func(v int64) { fmt.Fprintf(&out, "%d;", uint64(v)) }
	write := func(v collectionValue) { deferredWriteValue(&out, v) }
	retain := func(table map[string][]collectionValue, rows []map[string]collectionValue, present, last bool, a, b collectionValue) {
		record(int64(len(table)))
		row, ok := table["row"]
		record(int64(boolDigit(ok)))
		record(int64(len(row)))
		for _, v := range row {
			write(v)
		}
		record(int64(len(rows)))
		for _, table := range rows {
			v, ok := table["leaf"]
			if !ok {
				v = zero
			}
			record(int64(len(table)))
			record(int64(boolDigit(ok)))
			write(v)
		}
		record(int64(boolDigit(present)))
		if last {
			write(b)
		} else {
			write(a)
		}
	}
	func() {
		original := map[string][]collectionValue{}
		if flag {
			original["row"] = []collectionValue{a, b}
		}
		saved, changed := pick(flag), copyNestedMapLeaf(leafB)
		defer retain(original, []map[string]collectionValue{saved, changed}, true, !flag, a, b)
		later := map[string][]collectionValue{"row": {b}}
		rows := []map[string]collectionValue{copyNestedMapLeaf(saved), copyNestedMapLeaf(changed), copyNestedMapLeaf(leafA)}
		defer retain(later, rows, true, true, b, a)
		func() {
			defer retain(nil, []map[string]collectionValue{pick(!flag)}, false, false, a, b)
			record(71)
		}()
		func() { defer retain(later, rows, true, true, a, b) }()
	}()
	fmt.Fprint(&out, "1|")
	return out.String()
}
