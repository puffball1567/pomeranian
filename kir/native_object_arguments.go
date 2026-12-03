package kir

// Native argument modes are explicit ABI data. The surrounding language still
// infers borrowing; callers do not annotate lifetimes or release these objects.
func nativeMethodOperation(op string) bool {
	return op == "method" || op == "const-method"
}

func nativeFreeOperation(op string) bool {
	return op == "factory" || op == "function"
}

// NativeObjectArgumentOwnership maps a native class passing mode to its
// language ownership contract. Discovery and validation use this same policy.
func NativeObjectArgumentOwnership(mode string) (OwnershipMode, bool) {
	switch mode {
	case "const-ref":
		return OwnershipBorrow, true
	case "ref":
		return OwnershipBorrowMut, true
	case "value", "rvalue-ref", "const-rvalue-ref":
		return OwnershipConsume, true
	default:
		return OwnershipBorrow, false
	}
}

func nativeArgumentOwnership(f Function, index int) OwnershipMode {
	if index == 0 && nativeMethodOperation(f.ForeignCPP.ObjectOperation) {
		return nativeReceiverOwnership(f.ForeignCPP)
	}
	if index < len(f.ForeignCPP.ParameterPassing) {
		mode, _ := NativeObjectArgumentOwnership(f.ForeignCPP.ParameterPassing[index])
		return mode
	}
	return OwnershipBorrow
}
