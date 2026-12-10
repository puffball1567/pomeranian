package kir

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
)

func usesAggregateBitCast(from, to Type) bool {
	return (isArray(from) || isArray(to) || isNativeStruct(from) || isNativeStruct(to)) &&
		(bitCastWidth(from) == 0 || bitCastWidth(to) == 0)
}

// UsesAggregateBitCasts reports representation casts that need target layout checks.
func (m Module) UsesAggregateBitCasts() bool {
	return len(aggregateBitCastTypes(m)) != 0
}

// Count field bytes independently of the target layout. The emitted static
// assertions confirm that this count covers the entire object representation.
func aggregateBitCastBytes(t Type) uint64 {
	if bits, _ := integerTypeWidth(t); bits != 0 {
		return uint64(bits / 8)
	}
	if length, element, ok := arrayDescriptor(t); ok {
		count := aggregateBitCastBytes(element)
		if count == 0 || length > math.MaxUint64/count {
			return 0
		}
		return length * count
	}
	fields, _, ok := nativeStructDescriptor(t)
	if !ok {
		return 0
	}
	var total uint64
	for _, field := range fields {
		count := aggregateBitCastBytes(field.Type)
		if count == 0 || count > math.MaxUint64-total {
			return 0
		}
		total += count
	}
	return total
}

func aggregateBitCastTypes(m Module) map[Type]uint64 {
	types := make(map[Type]uint64)
	for _, f := range m.Functions {
		walkStatementExpressions(f.Body, func(e Expression) {
			if e.Op != "bit-cast" || len(e.Arguments) != 1 {
				return
			}
			from := e.Arguments[0].Type
			if usesAggregateBitCast(from, e.Type) {
				types[e.Type], types[from] = aggregateBitCastBytes(e.Type), aggregateBitCastBytes(from)
			}
		})
	}
	return types
}

func emitCPPAggregateBitCastGuards(m Module) string {
	types := aggregateBitCastTypes(m)
	var out strings.Builder
	for _, typ := range slices.Sorted(maps.Keys(types)) {
		name := cppType(typ)
		fmt.Fprintf(&out, "static_assert(sizeof(%s) == %dULL, \"aggregate bitCast requires a padding-free target layout\");\n", name, types[typ])
		fmt.Fprintf(&out, "static_assert(std::is_trivially_copyable_v<%s> && std::has_unique_object_representations_v<%s>, \"aggregate bitCast requires a unique trivially copyable representation\");\n", name, name)
	}
	return out.String()
}
