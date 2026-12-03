package kir

import "fmt"

// A discarded owner must produce independent temporary storage. A cast of an
// existing owner or std::move(owner) to void does not destroy a C++ temporary.
func validateDiscardOwner(e Expression) error {
	if isOwnedScalar(e.Type) && e.Op != "owned-new" && e.Op != "call" {
		return fmt.Errorf("discarded scalar owner requires a fresh constructor or call result")
	}
	if isOwnedArray(e.Type) && !ownedArrayFactory(e) {
		return fmt.Errorf("discarded owning array requires an independent result")
	}
	if (isOwnedRecord(e.Type) || isNativeObject(e.Type) || isBoundedBox(e.Type)) && e.Op != "call" && e.Op != "record-new" && e.Op != "record-merge" && e.Op != "bounded-new" {
		return fmt.Errorf("discarded owning record requires a fresh constructor or call result")
	}
	return nil
}
