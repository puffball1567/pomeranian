package kir

import "fmt"

// Receiver qualifiers preserve native member-pointer identity. Rvalue calls
// consume the language owner even if the native method does not move its fields.
func validateNativeReceiverQualifier(f *ForeignCPP) error {
	if f.ReceiverQualifier == "" {
		return nil
	}
	if f.ReceiverQualifier != "&" && f.ReceiverQualifier != "&&" {
		return fmt.Errorf("native receiver qualifier must be & or &&")
	}
	if f.ObjectOperation != "method" && f.ObjectOperation != "const-method" {
		return fmt.Errorf("receiver qualifiers require a native instance method")
	}
	return nil
}

func nativeReceiverOwnership(f *ForeignCPP) OwnershipMode {
	if f.ReceiverQualifier == "&&" {
		return OwnershipConsume
	}
	if f.ObjectOperation == "method" {
		return OwnershipBorrowMut
	}
	return OwnershipBorrow
}

func cppNativeReceiver(f *ForeignCPP) (qualifier, receiver string) {
	if f.ObjectOperation == "const-method" {
		qualifier = " const"
	}
	if f.ReceiverQualifier != "" {
		qualifier += " " + f.ReceiverQualifier
	}
	qualifier += " noexcept"
	receiver = "p0.get()"
	if f.ReceiverQualifier == "&&" {
		receiver = "std::move(" + receiver + ")"
	}
	return
}
