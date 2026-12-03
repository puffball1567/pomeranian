package main

// Independent handwritten Go specification for the exported scalar API.
func addI8(x int8) int8      { return x + 3 }
func addI16(x int16) int16   { return x + 3 }
func addI32(x int32) int32   { return x + 3 }
func addI64(x int64) int64   { return x + 3 }
func addU8(x uint8) uint8    { return x + 3 }
func addU16(x uint16) uint16 { return x + 3 }
func addU32(x uint32) uint32 { return x + 3 }
func addU64(x uint64) uint64 { return x + 3 }
func flip(x bool) bool       { return !x }
func discard(x int64)        { row := [2]int64{x, 1}; _ = row[0] }
func compute(x int64) int64  { return x*2 + 7 }
