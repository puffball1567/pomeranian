package scalars

func len(value int32) int32       { return value + int32(1) }
func cap(value int32) int32       { return value + int32(2) }
func append(value int32) int32    { return value + int32(3) }
func copy(value int32) int32      { return value + int32(4) }
func delete(value int32) int32    { return value + int32(5) }
func clear(value int32) int32     { return value + int32(6) }
func min(value int32) int32       { return value + int32(7) }
func max(value int32) int32       { return value + int32(8) }
func makeSlice(value int32) int32 { return value + int32(9) }
func makeMap(value int32) int32   { return value + int32(10) }
func copyArray(value int32) int32 { return value + int32(11) }
func viewArray(value int32) int32 { return value + int32(12) }

func shadowUse() int32 {
	return len(int32(1)) + cap(int32(1)) + append(int32(1)) + copy(int32(1)) +
		delete(int32(1)) + clear(int32(1)) + min(int32(1)) + max(int32(1)) +
		makeSlice(int32(1)) + makeMap(int32(1)) + copyArray(int32(1)) + viewArray(int32(1))
}

func localShadow() int32 {
	len := func(value int32) int32 {
		return value + int32(8)
	}
	return len(int32(1))
}
