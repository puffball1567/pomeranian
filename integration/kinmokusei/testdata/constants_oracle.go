package main

// Handwritten independently. Pure constants use Go const; runtime immutable
// bindings use Go locals initialized once and never assigned afterward.
func I8(value int64) int64 {
	const top int8 = 127
	const mask int8 = ^int8(0)
	const offset int8 = top + mask
	saved := int8(value)
	changed := saved
	changed++
	return int64(saved) ^ int64(changed) ^ int64(offset)
}
func I16(value int64) int64 {
	const top int16 = 32767
	const mask int16 = ^int16(0)
	const offset int16 = top + mask
	saved := int16(value)
	changed := saved
	changed++
	return int64(saved) ^ int64(changed) ^ int64(offset)
}
func I32(value int64) int64 {
	const top int32 = 2147483647
	const mask int32 = ^int32(0)
	const offset int32 = top + mask
	saved := int32(value)
	changed := saved
	changed++
	return int64(saved) ^ int64(changed) ^ int64(offset)
}
func I64(value int64) int64 {
	const top int64 = 9223372036854775807
	const mask int64 = ^int64(0)
	const offset int64 = top + mask
	saved := value
	changed := saved
	changed++
	return saved ^ changed ^ offset
}
func U8(value int64) int64 {
	const top uint8 = 255
	const mask uint8 = ^uint8(0)
	const offset uint8 = top &^ (mask >> 1)
	saved := uint8(value)
	changed := saved
	changed++
	return int64(saved) ^ int64(changed) ^ int64(offset)
}
func U16(value int64) int64 {
	const top uint16 = 65535
	const mask uint16 = ^uint16(0)
	const offset uint16 = top &^ (mask >> 1)
	saved := uint16(value)
	changed := saved
	changed++
	return int64(saved) ^ int64(changed) ^ int64(offset)
}
func U32(value int64) int64 {
	const top uint32 = 4294967295
	const mask uint32 = ^uint32(0)
	const offset uint32 = top &^ (mask >> 1)
	saved := uint32(value)
	changed := saved
	changed++
	return int64(saved) ^ int64(changed) ^ int64(offset)
}
func U64(value int64) int64 {
	const top uint64 = 18446744073709551615
	const mask uint64 = ^uint64(0)
	const offset uint64 = top &^ (mask >> 1)
	saved := uint64(value)
	changed := saved
	changed++
	runtimeOffset := offset
	return int64(saved) ^ int64(changed) ^ int64(runtimeOffset)
}
func Adjust(value int64) int64 { return value*3 + 1 }
func Snapshot(value int64) int64 {
	saved := Adjust(value)
	value++
	alias := saved
	return saved ^ (alias >> 3) ^ value
}
func Evaluate(value int64, mode uint32) int64 {
	switch mode {
	case 0:
		return I8(value)
	case 1:
		return I16(value)
	case 2:
		return I32(value)
	case 3:
		return I64(value)
	case 4:
		return U8(value)
	case 5:
		return U16(value)
	case 6:
		return U32(value)
	case 7:
		return U64(value)
	case 8:
		const yes bool = !false && (7 > 3)
		positive := value > 0
		value = -value
		if yes && positive {
			return value
		}
		return 19
	case 9:
		saved := value
		{
			saved := saved + 1
			return saved
		}
	case 10:
		return Snapshot(value)
	case 11:
		const one uint64 = 1
		return int64(one << (uint32(value) & 127))
	case 12:
		const one int64 = -1
		return one >> (uint32(value) & 127)
	case 13:
		const value int64 = 31
		const quotient int64 = 17 / 3
		return value + quotient
	case 14:
		const small = uint8(7)
		const inverse = ^small
		return value + int64(inverse)
	default:
		_ = Adjust(value)
		const exact int64 = ((1 << 80) >> 64) + (17/3)*-2
		return value ^ exact
	}
}
func result() int64 { return Evaluate(3, 10) }
