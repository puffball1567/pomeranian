package kir

// Total-order keys exclude floating NaNs and symbolic ordered parameters,
// whose constraint also admits floating-point values. Native enum comparison
// guards retain the real scoped identity and reject unreviewed ADL operators.
func totalOrderValueType(function Function, typ Type) bool {
	return satisfiesIntegerConstraint(function, typ, "integer") || typ == TypeBool || typ == TypeString || isNativeEnum(typ)
}
