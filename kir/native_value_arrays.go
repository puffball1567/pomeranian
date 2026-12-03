package kir

import (
	"strconv"
	"strings"
)

// NativeSnapshotType admits independent C++ value snapshots, including fixed
// arrays of at most eight dimensions and 4096 scalar/enum/string leaves. Parsing is
// iterative so an untrusted type spelling cannot trigger recursive expansion.
func NativeSnapshotType(typ Type) bool {
	elements := uint64(1)
	for depth := 0; ; depth++ {
		if managedScalarPayload(typ) || isNativeEnum(typ) || depth > 0 && typ == TypeString {
			return true
		}
		if depth == 8 {
			return false
		}
		body, ok := strings.CutPrefix(string(typ), "array:")
		if !ok {
			return false
		}
		bound, element, ok := strings.Cut(body, ":")
		if !ok {
			return false
		}
		n, err := strconv.ParseUint(bound, 10, 32)
		if err != nil || strconv.FormatUint(n, 10) != bound || n > 4096 {
			return false
		}
		// Empty dimensions still occupy an object slot and must not erase the
		// budget for enormous inner types during native template instantiation.
		if n == 0 {
			n = 1
		}
		if elements > 4096/n {
			return false
		}
		elements *= n
		typ = Type(element)
	}
}
