package freestandingdirectcbool

type Flag bool

func below(left, right uint32) bool {
	return left < right
}

func atMost(left, right uint16) bool {
	return left <= right
}

func above(left, right uint64) bool {
	return left > right
}

func atLeast(left, right uint8) bool {
	return left >= right
}

func same(left, right uint32) Flag {
	return Flag(left == right)
}

func differs(left, right Flag) bool {
	return left != right
}

func equalFlags(left, right Flag) bool {
	return left == right
}

func exclusive(left, right Flag) bool {
	return bool(left) && !bool(right) || !bool(left) && bool(right)
}

func signedBelow(left, right int32) bool {
	return left < right
}

func signedAtMost(left, right int8) bool {
	return left <= right
}

func signedAbove(left, right int64) bool {
	return left > right
}

func signedAtLeast(left, right int16) bool {
	return left >= right
}

func signedSame(left, right int32) bool {
	return left == right
}

func signedDiffers(left, right int32) bool {
	return left != right
}

func Result() bool {
	return below(3, 4) && atMost(9, 9) && above(10, 9) && atLeast(8, 8) &&
		bool(same(42, 42)) && differs(Flag(true), Flag(false)) &&
		equalFlags(Flag(true), Flag(true)) && exclusive(Flag(true), Flag(false)) &&
		signedBelow(-2, -1) && signedAtMost(-8, -8) && signedAbove(-1, -2) &&
		signedAtLeast(32767, -1) && signedSame(-4, -4) && signedDiffers(-4, 4)
}
