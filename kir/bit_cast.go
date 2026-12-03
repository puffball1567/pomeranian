package kir

import "fmt"

func bitCastWidth(t Type) uint64 {
	if bits, _ := integerTypeWidth(t); bits != 0 {
		return uint64(bits / 8)
	}
	if t == TypeF32 {
		return 4
	}
	if t == TypeF64 {
		return 8
	}
	if n, element, ok := ArrayInfo(t); ok && element == TypeU8 && (n == 1 || n == 2 || n == 4 || n == 8) {
		return n
	}
	return 0
}

func validateBitCast(e Expression) error {
	if len(e.Arguments) != 1 || bitCastWidth(e.Type) == 0 || bitCastWidth(e.Type) != bitCastWidth(e.Arguments[0].Type) {
		return fmt.Errorf("bit-cast requires same-sized integers, float32/float64 or fixed uint8 arrays")
	}
	if e.Name != "" || e.Value != "" || e.Target != "" || e.Operator != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 || len(e.Fields) != 0 {
		return fmt.Errorf("bit-cast carries unrelated metadata")
	}
	return nil
}

func emitCPPBitCast(e Expression, argument string) string {
	// Integer literals use LL/ULL spelling in C++. Restore the checked source
	// type before representation conversion instead of bit-casting that suffix.
	if e.Arguments[0].Op == "constant" && isRuntimeInteger(e.Arguments[0].Type) {
		argument = "static_cast<" + cppType(e.Arguments[0].Type) + ">(" + argument + ")"
	}
	return "std::bit_cast<" + cppType(e.Type) + ">(" + argument + ")"
}
