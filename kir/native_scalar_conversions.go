package kir

import "fmt"

// Conversion names contain only canonical scalar type tokens. They are not
// arbitrary C++ type expressions; the exact member signature is still checked.
var nativeScalarConversions = []struct {
	name string
	typ  Type
}{
	{"operator bool", TypeBool},
	{"operator std::int8_t", TypeI8}, {"operator std::uint8_t", TypeU8},
	{"operator std::int16_t", TypeI16}, {"operator std::uint16_t", TypeU16},
	{"operator std::int32_t", TypeI32}, {"operator std::uint32_t", TypeU32},
	{"operator std::int64_t", TypeI64}, {"operator std::uint64_t", TypeU64},
	{"operator float", TypeF32}, {"operator double", TypeF64},
}

func NativeScalarConversionType(name string) (Type, bool) {
	for _, c := range nativeScalarConversions {
		if c.name == name {
			return c.typ, true
		}
	}
	return "", false
}

func validateNativeScalarConversion(f Function) error {
	c := f.ForeignCPP
	if typ, ok := NativeScalarConversionType(c.Symbol); ok {
		if !nativeMethodOperation(c.ObjectOperation) || len(f.Parameters) != 1 || f.Result != typ || c.ResultPassing != "" || c.ResultLifetime != "" || len(c.TemplateArguments) != 0 || len(c.TemplateSpecialization) != 0 {
			return fmt.Errorf("scalar conversion requires one receiver, its exact scalar result and no template arguments")
		}
	}
	return nil
}
