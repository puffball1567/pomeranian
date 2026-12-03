package kir

import "fmt"

func mapSelectionOperation(op string) bool {
	return op == "map-pick" || op == "map-omit"
}

func validateMapSelection(e Expression) error {
	if len(e.Arguments) != 2 {
		return fmt.Errorf("Map selection requires a Map and one key array")
	}
	table, keys := e.Arguments[0].Type, e.Arguments[1].Type
	key, _, ok := MapInfo(table)
	_, element, array := ArrayInfo(keys)
	if !array {
		element, array = DynamicArrayInfo(keys)
	}
	if !ok || !array || e.Type != table || element != key {
		return fmt.Errorf("Map selection requires an array of exactly the Map key type and an identical Map result")
	}
	return nil
}

func emitCPPMapSelectionBody(e Expression) string {
	if e.Op == "map-omit" {
		return "for (const auto& kir_map_key : kir_map_arg1) kir_map_arg0.erase(kir_map_key); return kir_map_arg0; "
	}
	return fmt.Sprintf("%s kir_map_out{}; for (const auto& kir_map_key : kir_map_arg1) { const auto kir_map_it = kir_map_arg0.find(kir_map_key); if (kir_map_it != kir_map_arg0.end()) kir_map_out.try_emplace(kir_map_it->first, kir_map_it->second); } return kir_map_out; ", cppType(e.Type))
}
