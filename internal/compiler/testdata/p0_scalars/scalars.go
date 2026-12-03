package scalars

type Small uint16
type OtherSmall uint16
type Label = string

func (value Small) Number() uint16 {
	return uint16(value)
}

func (value OtherSmall) Number() uint16 {
	return uint16(value) + uint16(1)
}

func NegativeShift(count int8) int32 {
	return int32(1) << count
}

func Divide(divisor int32) int32 {
	return int32(12) / divisor
}

func Updates() uint16 {
	value := uint16(10)
	value += uint16(2)
	value -= uint16(1)
	value *= uint16(3)
	value /= uint16(3)
	value %= uint16(7)
	value |= uint16(8)
	value &= uint16(14)
	value ^= uint16(3)
	value &^= uint16(2)
	value <<= uint8(1)
	value >>= uint8(2)
	value++
	value--
	return value
}

func NamedBits(value Small, count uint8) Small {
	mixed := (value | Small(8)) & Small(15)
	mixed ^= Small(3)
	mixed &^= Small(4)
	return (mixed << count) >> count
}

func Result() int64 {
	i8 := int8(120)
	i8 = i8 + int8(10)
	i16 := int16(-30000)
	i32 := int32(-4)
	i64 := int64(5)
	u8 := uint8(250)
	u8 = u8 + uint8(10)
	u16 := uint16(6)
	u32 := uint32(7)
	u64 := uint64(8)
	var octet byte = byte(9)
	f32 := float32(1.5) * float32(2)
	f64 := float64(5) / float64(2)
	label := Label("go" + "nim")
	bits := (u16 | uint16(8)) &^ uint16(2)
	shifted := u32 << uint8(2)
	wideShift := u32 << uint8(40)
	signedShift := int32(-8) >> uint8(2)
	signedWideShift := int32(-8) >> uint8(40)
	var values [2]uint64
	values[0] = u64
	values[1] = uint64(octet)

	if i8 != int8(-126) || i16 != int16(-30000) || i32 != int32(-4) || i64 != int64(5) {
		return int64(1)
	}
	if u8 != uint8(4) || bits != uint16(12) || shifted != uint32(28) || wideShift != uint32(0) || signedShift != int32(-2) || signedWideShift != int32(-1) {
		return int64(2)
	}
	if f32 != float32(3) || f64 != float64(2.5) || label != Label("gonim") {
		return int64(3)
	}
	if values[0]+values[1] != uint64(17) || ^octet != byte(246) {
		return int64(4)
	}
	if Small(3).Number() != uint16(3) || OtherSmall(3).Number() != uint16(4) {
		return int64(5)
	}
	named := Small(4)
	named++
	named--
	named += Small(2)
	if named != Small(6) || Updates() != uint16(6) || Divide(int32(3)) != int32(4) || NamedBits(Small(6), uint8(1)) != Small(9) || shadowUse() != int32(90) || localShadow() != int32(9) || !unsignedMatrix() {
		return int64(6)
	}
	return int64(2026)
}
