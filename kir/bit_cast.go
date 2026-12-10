package kir

import "fmt"

func bitCastWidth(t Type) uint64 {
	if t == TypeBool {
		return 1
	}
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
	if len(e.Arguments) != 1 {
		return fmt.Errorf("bit-cast requires same-sized integers, float32/float64 or fixed uint8 arrays")
	}
	from := e.Arguments[0].Type
	if usesAggregateBitCast(from, e.Type) {
		sourceBytes, resultBytes := aggregateBitCastBytes(from), aggregateBitCastBytes(e.Type)
		if sourceBytes == 0 || resultBytes == 0 {
			return fmt.Errorf("aggregate bit-cast requires fixed-width integers or nonempty arrays and native structs with fixed-width integer members")
		}
		if sourceBytes != resultBytes {
			return fmt.Errorf("aggregate bit-cast requires equal payload byte counts")
		}
	} else if bitCastWidth(e.Type) == 0 || bitCastWidth(e.Type) != bitCastWidth(from) {
		return fmt.Errorf("bit-cast requires same-sized integers, float32/float64 or fixed uint8 arrays")
	}
	if e.Type == TypeBool && from != TypeBool {
		return fmt.Errorf("bit-cast to boolean requires a boolean source")
	}
	if e.Name != "" || e.Value != "" || e.Target != "" || e.Operator != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 || len(e.Fields) != 0 {
		return fmt.Errorf("bit-cast carries unrelated metadata")
	}
	return nil
}

func cppBooleanBitCastGuard(m Module) string {
	for _, f := range m.Functions {
		usesBoolean := false
		walkStatementExpressions(f.Body, func(e Expression) {
			usesBoolean = usesBoolean || e.Op == "bit-cast" && e.Arguments[0].Type == TypeBool && e.Type != TypeBool
		})
		if usesBoolean {
			return "static_assert(sizeof(bool) == 1 && std::has_unique_object_representations_v<bool>, \"boolean bit-casts require a unique one-byte representation\");\n"
		}
	}
	return ""
}

func emitCPPBitCast(e Expression, argument string) string {
	// Integer literals use LL/ULL spelling in C++. Restore the checked source
	// type before representation conversion instead of bit-casting that suffix.
	if e.Arguments[0].Op == "constant" && isRuntimeInteger(e.Arguments[0].Type) {
		argument = "static_cast<" + cppType(e.Arguments[0].Type) + ">(" + argument + ")"
	}
	return "std::bit_cast<" + cppType(e.Type) + ">(" + argument + ")"
}
