package cppfrontendtest

import "unsafe"

// The oracle uses Go's native ABI only for the nonempty scalar/array/record
// subset shared with the tested C++ target. Empty C++ object size is checked
// independently; Go's zero-sized objects are not used as its size oracle.
func handwrittenGenericLayout[T, U testNumeric]() []int64 {
	var a T
	var row [3]T
	var pair struct {
		a T
		b U
	}
	var packet struct {
		a uint8
		b T
		c [2]U
		d bool
	}
	var nested struct {
		head  uint8
		inner struct {
			a T
			b U
		}
		tail [2]T
	}
	var rows [2]struct {
		a T
		b U
	}
	return []int64{
		int64(unsafe.Sizeof(a)), int64(unsafe.Alignof(a)), int64(unsafe.Sizeof(row)), int64(unsafe.Alignof(row)),
		int64(unsafe.Sizeof(packet)), int64(unsafe.Alignof(packet)), int64(unsafe.Offsetof(packet.b)), int64(unsafe.Offsetof(packet.c)), int64(unsafe.Offsetof(packet.d)),
		int64(unsafe.Sizeof(nested)), int64(unsafe.Alignof(nested)), int64(unsafe.Offsetof(nested.inner) + unsafe.Offsetof(nested.inner.a)), int64(unsafe.Offsetof(nested.inner) + unsafe.Offsetof(nested.inner.b)), int64(unsafe.Offsetof(nested.tail)),
		int64(unsafe.Sizeof(rows)), int64(unsafe.Alignof(rows)), 1, 1, 1, int64(unsafe.Offsetof(pair.b)),
	}
}

func genericLayoutReferencePairs[T testNumeric]() [][]int64 {
	return [][]int64{handwrittenGenericLayout[T, int8](), handwrittenGenericLayout[T, int16](), handwrittenGenericLayout[T, int32](), handwrittenGenericLayout[T, int64](), handwrittenGenericLayout[T, uint8](), handwrittenGenericLayout[T, uint16](), handwrittenGenericLayout[T, uint32](), handwrittenGenericLayout[T, uint64](), handwrittenGenericLayout[T, float32](), handwrittenGenericLayout[T, float64]()}
}

func genericLayoutReference() [][][]int64 {
	return [][][]int64{genericLayoutReferencePairs[int8](), genericLayoutReferencePairs[int16](), genericLayoutReferencePairs[int32](), genericLayoutReferencePairs[int64](), genericLayoutReferencePairs[uint8](), genericLayoutReferencePairs[uint16](), genericLayoutReferencePairs[uint32](), genericLayoutReferencePairs[uint64](), genericLayoutReferencePairs[float32](), genericLayoutReferencePairs[float64]()}
}
