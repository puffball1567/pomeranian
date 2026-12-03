package kir

import "fmt"

func validateMapBulk(e Expression) error {
	if len(e.Arguments) != 2 {
		return fmt.Errorf("Map bulk operation requires two operands")
	}
	first, second := e.Arguments[0].Type, e.Arguments[1].Type
	if e.Op == "map-merge" {
		if !isMap(first) || first != second || e.Type != first {
			return fmt.Errorf("map merge requires identical Map operand/result types")
		}
		return nil
	}
	key, keys := DynamicArrayInfo(first)
	value, values := DynamicArrayInfo(second)
	table := MapType(key, value)
	if !keys || !values || !isMap(table) || e.Type != mapGetResult(table) {
		return fmt.Errorf("map construction requires typed key/value Arrays and a checked Map result")
	}
	return nil
}

func emitCPPMapBulkBody(e Expression) string {
	if e.Op == "map-merge" {
		return "for (const auto& kir_map_item : kir_map_arg1) { kir_map_arg0.insert_or_assign(kir_map_item.first, kir_map_item.second); } return kir_map_arg0; "
	}
	// Equal lengths make the paired iterator valid for every key. Borrow both
	// inputs without indexed access; no iterator or boolean proxy escapes.
	return fmt.Sprintf("%s kir_map_out{}; if (kir_map_arg0.size() != kir_map_arg1.size()) return kir_map_out; kir_map_out.F1.reserve(kir_map_arg0.size()); auto kir_map_value = kir_map_arg1.cbegin(); for (const auto& kir_map_key : kir_map_arg0) { kir_map_out.F1.insert_or_assign(kir_map_key, *kir_map_value); ++kir_map_value; } kir_map_out.F0 = true; return kir_map_out; ", cppType(e.Type))
}
