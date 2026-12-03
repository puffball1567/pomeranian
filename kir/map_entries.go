package kir

import "fmt"

func mapEntryType(key, value Type) Type {
	return RecordType([]RecordField{{Name: "key", Type: key}, {Name: "value", Type: value}})
}

func validateMapEntries(e Expression) error {
	if len(e.Arguments) != 1 {
		return fmt.Errorf("Map entries operation requires one operand")
	}
	if e.Op == "map-entries" || e.Op == "map-pairs" {
		key, value, ok := MapInfo(e.Arguments[0].Type)
		if !ok {
			return fmt.Errorf("Map entry snapshot requires a Map operand")
		}
		element := mapEntryType(key, value)
		if e.Op == "map-pairs" {
			element = pairTupleType(key, value)
		}
		if e.Type != DynamicArrayType(element) {
			return fmt.Errorf("Map entry snapshot requires a matching record or positional pair Array")
		}
		return nil
	}
	element, ok := DynamicArrayInfo(e.Arguments[0].Type)
	fields, record := RecordInfo(element)
	keyName, valueName := "key", "value"
	if e.Op == "map-from-pairs" {
		keyName, valueName = "item_00", "item_01"
	}
	if !ok || !record || len(fields) != 2 || fields[0].Name != keyName || fields[1].Name != valueName || !isMap(e.Type) || e.Type != MapType(fields[0].Type, fields[1].Type) {
		return fmt.Errorf("Map construction requires an Array of matching entry records or positional pairs")
	}
	return nil
}

func emitCPPMapEntriesBody(e Expression) string {
	if e.Op == "map-from-entries" || e.Op == "map-from-pairs" {
		return fmt.Sprintf("%s kir_map_out{}; kir_map_out.reserve(kir_map_arg0.size()); for (const auto& kir_map_entry : kir_map_arg0) { kir_map_out.insert_or_assign(kir_map_entry.F0, kir_map_entry.F1); } return kir_map_out; ", cppType(e.Type))
	}
	element, _ := DynamicArrayInfo(e.Type)
	return fmt.Sprintf("%s kir_map_out{}; kir_map_out.reserve(kir_map_arg0.size()); for (const auto& kir_map_entry : kir_map_arg0) { kir_map_out.push_back(%s{kir_map_entry.first, kir_map_entry.second}); } return kir_map_out; ", cppType(e.Type), cppType(element))
}
