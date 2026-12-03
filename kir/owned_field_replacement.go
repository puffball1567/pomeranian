package kir

import "fmt"

// Replacing a direct Box or owning-array field preserves a whole record. Only
// complete independently available owners may supply the new field value.
func validateOwnedFieldReplacement(element Type, s Statement) error {
	direct := s.Op == "record-set" && len(s.Fields) == 1 || s.Op == "value-set" && len(s.Path) == 1 && s.Path[0].Field != "" && s.Path[0].Index == nil
	if !direct || (!isOwnedScalar(element) && !isOwnedArray(element)) || (s.Op != "record-set" && s.Op != "value-set") || s.Value.Type != element || !ownerSelectionBranch(*s.Value) {
		return fmt.Errorf("owner field replacement requires a matching whole Box or owning-array value; partial moves and compound owner updates are not supported")
	}
	return nil
}

// Construct the incoming owner before replacing the old one. Move assignment
// releases the old allocation automatically; no empty field or manual release
// exists between preparation and installation.
func emitCPPOwnedFieldReplacement(target string, element Type, value Expression, rhs string) string {
	if value.Op == "variable" {
		rhs = "std::move(" + rhs + ")"
	}
	return "{ " + cppType(element) + " kir_replacement = " + rhs + "; " + target + " = std::move(kir_replacement); }"
}
