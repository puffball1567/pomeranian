package kir

// A field can be borrowed or transferred from an independent whole-record
// temporary. Call staging retains the whole record through invocation; a
// consuming parameter moves the field only at the final call. Value contexts
// move the field into its destination and release the remaining record fields.
func temporaryOwnerFieldArgument(e Expression) bool {
	return (isOwnedScalar(e.Type) || isOwnedArray(e.Type)) && ownerRecordProjection(e) &&
		ownerCallRValue(e.Arguments[0])
}
