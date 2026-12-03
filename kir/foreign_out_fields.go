package kir

import "fmt"

func foreignOutFieldsMode(mode string) bool {
	return mode == "out-fields" || mode == "out-fields-status"
}

// Explicit native order is independent of canonical record layout. Each field
// is separate caller-owned storage, not a native record layout contract.
func validateForeignOutFields(value, status Type, contract *ForeignCPP) error {
	order := contract.OutputFields
	fields, ok := RecordInfo(value)
	if !ok || len(fields) == 0 || len(fields) > 64 || len(order) != len(fields) {
		return fmt.Errorf("out-fields requires a record of 1..64 output fields and a complete outputFields order")
	}
	if len(contract.OutputPassing) != 0 && len(contract.OutputPassing) != len(order) {
		return fmt.Errorf("outputPassing must match outputFields length")
	}
	units := uint64(0)
	if status != TypeVoid {
		units = 1
	}
	seen := make(map[string]bool, len(order))
	for i, name := range order {
		_, typ, found := RecordFieldInfo(value, name)
		if !found || seen[name] {
			return fmt.Errorf("outputFields must name each output field exactly once")
		}
		seen[name] = true
		slots, err := foreignOutputUnits(typ, foreignOutputPassing(contract, i), contract.LanguageLinkage)
		if err != nil {
			return err
		}
		if slots > 4096-units {
			return fmt.Errorf("output record exceeds 4096 storage units including status")
		}
		units += slots
	}
	return nil
}

func cppForeignOutFields(value Type, contract *ForeignCPP) ([]string, []string) {
	var types, args []string
	for i, name := range contract.OutputFields {
		slot, typ, _ := RecordFieldInfo(value, name)
		field := "kir_output." + recordSlot(slot)
		switch foreignOutputPassing(contract, i) {
		case "pointer":
			types = append(types, cppType(typ)+"*")
			args = append(args, "&"+field)
		case "reference":
			types = append(types, cppType(typ)+"&")
			args = append(args, field)
		case "buffer":
			n, element, _ := ArrayInfo(typ)
			pointer := field + ".data()"
			if n == 0 {
				pointer = "nullptr"
			}
			types = append(types, cppType(element)+"*", "std::size_t")
			args = append(args, pointer, field+".size()")
		}
	}
	return types, args
}
