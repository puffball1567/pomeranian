package cppfrontendtest

import "sort"

type goBorrowedSortRow[T any] struct {
	id, rank int64
	value    T
}
type goBorrowedSortState struct{ trace, calls, mode uint64 }

func (s *goBorrowedSortState) observe(a, b int64) uint64 {
	old := s.trace
	s.calls++
	s.trace = old*1099511628211 + uint64(a+1)*17 + uint64(b+1)
	return old
}

// Independent value runs specify the observable comparison schedule. The
// native emitter merges indices into private buffers instead.
func borrowedMerge[T any](values []T, compare func(T, T) int64) []T {
	runs := make([][]T, len(values))
	for i, v := range values {
		runs[i] = []T{v}
	}
	for len(runs) > 1 {
		var next [][]T
		for i := 0; i < len(runs); i += 2 {
			if i+1 == len(runs) {
				next = append(next, runs[i])
				continue
			}
			left, right := runs[i], runs[i+1]
			var merged []T
			for len(left) > 0 && len(right) > 0 {
				if compare(left[0], right[0]) <= 0 {
					merged = append(merged, left[0])
					left = left[1:]
				} else {
					merged = append(merged, right[0])
					right = right[1:]
				}
			}
			merged = append(merged, left...)
			merged = append(merged, right...)
			next = append(next, merged)
		}
		runs = next
	}
	if len(runs) == 0 {
		return nil
	}
	return runs[0]
}
func borrowedSortReferenceTyped[T any](f collectionFixture, seed uint64) []collectionValue {
	ranks := []int64{int64(seed % 5), 2, -1, int64(seed % 5), 0}
	var xs []goBorrowedSortRow[T]
	for i, v := range f.values(seed) {
		xs = append(xs, goBorrowedSortRow[T]{int64(i), ranks[i], v.value.(T)})
	}
	var outputs [][]goBorrowedSortRow[T]
	var stats []uint64
	for _, flipped := range []bool{false, true} {
		state := goBorrowedSortState{trace: seed, mode: seed % 4}
		values := borrowedMerge(xs, func(a, b goBorrowedSortRow[T]) int64 {
			if flipped && seed%2 != 0 {
				a, b = b, a
			}
			old := state.observe(a.id, b.id)
			switch state.mode {
			case 0:
				if a.rank < b.rank {
					return -1
				}
				if a.rank > b.rank {
					return 1
				}
				return 0
			case 1:
				return 1
			case 2:
				return -1
			default:
				if old%3 == 0 {
					return 0
				}
				if old%2 == 0 {
					return -1
				}
				return 1
			}
		})
		outputs = append(outputs, values)
		stats = append(stats, state.calls, state.trace)
	}
	for _, offset := range []int64{0, int64(seed % 3)} {
		state := goBorrowedSortState{trace: seed}
		keys := make([]int64, len(xs))
		indices := make([]int, len(xs))
		for i, v := range xs {
			old := state.observe(v.id, int64(i))
			keys[i] = (v.rank+int64(old%7)+int64(i))%5 + offset
			indices[i] = i
		}
		sort.SliceStable(indices, func(i, j int) bool { return keys[indices[i]] < keys[indices[j]] })
		var values []goBorrowedSortRow[T]
		for _, i := range indices {
			values = append(values, xs[i])
		}
		outputs = append(outputs, values)
		stats = append(stats, state.calls, state.trace)
	}
	var out []collectionValue
	for _, rows := range append(append([][]goBorrowedSortRow[T](nil), outputs...), xs, xs) {
		for _, v := range rows {
			out = append(out, collectionToken(v.value))
		}
	}
	for _, rows := range outputs {
		for _, v := range rows {
			out = append(out, collectionToken(uint64(v.id)))
		}
	}
	for _, v := range stats {
		out = append(out, collectionToken(v))
	}
	return out
}
func borrowedSortReference(f collectionFixture, seed uint64) []collectionValue {
	switch f.name {
	case "int8":
		return borrowedSortReferenceTyped[int8](f, seed)
	case "int16":
		return borrowedSortReferenceTyped[int16](f, seed)
	case "int32":
		return borrowedSortReferenceTyped[int32](f, seed)
	case "int64":
		return borrowedSortReferenceTyped[int64](f, seed)
	case "uint8":
		return borrowedSortReferenceTyped[uint8](f, seed)
	case "uint16":
		return borrowedSortReferenceTyped[uint16](f, seed)
	case "uint32":
		return borrowedSortReferenceTyped[uint32](f, seed)
	case "uint64":
		return borrowedSortReferenceTyped[uint64](f, seed)
	case "boolean":
		return borrowedSortReferenceTyped[bool](f, seed)
	case "float32":
		return borrowedSortReferenceTyped[float32](f, seed)
	case "float64":
		return borrowedSortReferenceTyped[float64](f, seed)
	case "string":
		return borrowedSortReferenceTyped[string](f, seed)
	}
	panic("unknown sort payload fixture")
}
