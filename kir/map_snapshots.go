package kir

import "fmt"

func mapSnapshotOperation(op string) bool { return op == "map-keys" || op == "map-values" }

func emitCPPMapSnapshotBody(e Expression) string {
	member := "first"
	if e.Op == "map-values" {
		member = "second"
	}
	// Output elements are values, never unordered_map references/iterators or
	// vector<bool> proxies. No insertion-order or paired-array order is promised.
	return fmt.Sprintf("%s kir_map_out{}; kir_map_out.reserve(kir_map_arg0.size()); for (const auto& kir_map_item : kir_map_arg0) kir_map_out.push_back(kir_map_item.%s); return kir_map_out; ", cppType(e.Type), member)
}
