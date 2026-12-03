package kir

import (
	"fmt"
	"strings"
)

// Stage operands once in source order. Lookups never insert, and returned
// values never expose a reference/iterator tied to the hash table's lifetime.
func emitCPPMap(e Expression, args []string) string {
	if e.Op == "map-new" {
		return cppType(e.Type) + "{}"
	}
	if e.Op == "map-clear" {
		// Evaluate an effectful receiver, but never copy entries just to discard them.
		return fmt.Sprintf("(static_cast<void>(%s), %s{})", args[0], cppType(e.Type))
	}
	var b strings.Builder
	fmt.Fprintf(&b, "([&]() noexcept -> %s { ", cppType(e.Type))
	for i, a := range args {
		binding := "auto"
		if cppBorrowMapReadKey(e, i) {
			binding = "const auto&"
		}
		if e.Op == "map-get-or" && i == 2 && cppStableValueOperand(e.Arguments[i]) {
			binding = "const auto&"
		}
		if mapSelectionOperation(e.Op) && (i == 1 || (e.Op == "map-pick" && cppReadOnlyOperand(e.Arguments[1]))) {
			binding = "const auto&"
		}
		if (i == 0 && (e.Op == "map-len" || e.Op == "map-get" || e.Op == "map-get-or" || e.Op == "map-has" || mapSnapshotOperation(e.Op) || e.Op == "map-from-arrays" || e.Op == "map-entries" || e.Op == "map-pairs" || e.Op == "map-from-entries" || e.Op == "map-from-pairs")) || (i == 1 && (e.Op == "map-from-arrays" || e.Op == "map-merge")) {
			pure := true
			for _, later := range e.Arguments[i+1:] {
				pure = pure && cppReadOnlyOperand(later)
			}
			if pure {
				binding = "const auto&"
			}
		}
		fmt.Fprintf(&b, "%s kir_map_arg%d = %s; ", binding, i, a)
	}
	switch e.Op {
	case "map-entries", "map-pairs", "map-from-entries", "map-from-pairs":
		b.WriteString(emitCPPMapEntriesBody(e))
	case "map-from-arrays", "map-merge":
		b.WriteString(emitCPPMapBulkBody(e))
	case "map-pick", "map-omit":
		b.WriteString(emitCPPMapSelectionBody(e))
	case "map-keys", "map-values":
		b.WriteString(emitCPPMapSnapshotBody(e))
	case "map-len":
		b.WriteString("return static_cast<std::int64_t>(kir_map_arg0.size()); ")
	case "map-has":
		b.WriteString("return kir_map_arg0.find(kir_map_arg1) != kir_map_arg0.end(); ")
	case "map-get":
		fmt.Fprintf(&b, "%s kir_map_out{}; const auto kir_map_it = kir_map_arg0.find(kir_map_arg1); if (kir_map_it != kir_map_arg0.end()) { kir_map_out.F0 = true; kir_map_out.F1 = kir_map_it->second; } return kir_map_out; ", cppType(e.Type))
	case "map-get-or":
		b.WriteString("const auto kir_map_it = kir_map_arg0.find(kir_map_arg1); if (kir_map_it == kir_map_arg0.end()) return kir_map_arg2; return kir_map_it->second; ")
	case "map-set":
		b.WriteString("kir_map_arg0.insert_or_assign(std::move(kir_map_arg1), std::move(kir_map_arg2)); return kir_map_arg0; ")
	case "map-delete":
		b.WriteString("kir_map_arg0.erase(kir_map_arg1); return kir_map_arg0; ")
	case "map-take":
		// Only the staged table is edited. The node owns the extracted value
		// until it is moved into the result, so no table borrow escapes.
		// Record fields are stored in canonical order: ok, rest, value.
		b.WriteString("auto kir_map_node = kir_map_arg0.extract(kir_map_arg1); if (kir_map_node.empty()) return {false, std::move(kir_map_arg0), {}}; return {true, std::move(kir_map_arg0), std::move(kir_map_node.mapped())}; ")
	}
	b.WriteString("}())")
	return b.String()
}

const cppMapPrelude = `
#include <unordered_map>
#include <utility>
#include <functional>
#include <type_traits>
#include <cstddef>
template <typename E> struct kir_enum_map_hash {
  std::size_t operator()(E value) const noexcept {
    using Underlying = std::underlying_type_t<E>;
    return std::hash<Underlying>{}(static_cast<Underlying>(value));
  }
};
template <typename E> struct kir_enum_map_equal {
  bool operator()(E left, E right) const noexcept {
    using Underlying = std::underlying_type_t<E>;
    return static_cast<Underlying>(left) == static_cast<Underlying>(right);
  }
};
`
