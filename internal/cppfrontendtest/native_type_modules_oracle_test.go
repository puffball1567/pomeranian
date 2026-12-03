package cppfrontendtest

import (
	"fmt"
	"strings"
)

func nativeTypeAliasReference[T enumInteger](x, y uint64) []uint64 {
	action := func(value T) T { return value }
	pair := [2]T{T(x), T(y)}
	row := struct {
		mode T
		pair [2]T
	}{action(pair[1]), pair}
	pair[0] = pair[1]
	return []uint64{uint64(row.mode), uint64(row.pair[0])}
}

func nativeTypeModuleVectors() (string, string) {
	var input, want strings.Builder
	for _, row := range taskDataInputs() {
		fmt.Fprintln(&input, row.x, row.y)
		counts := &enumResourceCounts{}
		values := referenceEnumValues(counts, row.x, row.y)
		values = append(values, referenceEnumEffects(uint8(row.x&3))...)
		values = append(values, counts.live, counts.created, counts.released)
		for _, extra := range [][]uint64{nativeTypeAliasReference[enumI8](row.x, row.y), nativeTypeAliasReference[enumI16](row.x, row.y), nativeTypeAliasReference[enumI32](row.x, row.y), nativeTypeAliasReference[enumI64](row.x, row.y), nativeTypeAliasReference[enumU8](row.x, row.y), nativeTypeAliasReference[enumU16](row.x, row.y), nativeTypeAliasReference[enumU32](row.x, row.y), nativeTypeAliasReference[enumU64](row.x, row.y)} {
			values = append(values, extra...)
		}
		ownerCounts := &enumResourceCounts{}
		p := referenceEnumHolder(ownerCounts, enumU64(row.x))
		before := p.read()
		p.set(enumU64(row.y))
		after := p.read()
		moved := p
		last := moved.read()
		moved.close()
		values = append(values, uint64(before), uint64(after), uint64(last), ownerCounts.live, ownerCounts.created, ownerCounts.released)
		for _, v := range values {
			fmt.Fprint(&want, v, " ")
		}
		fmt.Fprintln(&want, 0)
	}
	return input.String(), want.String()
}
