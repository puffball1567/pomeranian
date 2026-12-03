// @spatial
// @initcheck
package kir

import (
	"fmt"
	"strings"
)

func mapPredicateOperation(op string) bool {
	return op == "map-filter" || op == "map-partition"
}

func validateMapPredicate(function Function, e Expression) error {
	if len(e.Arguments) < 2 || e.Name != "" || e.Target != "" || e.Value != "" ||
		e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("Map predicate requires a Map and a callback without unrelated metadata")
	}
	table, predicate := e.Arguments[0].Type, e.Arguments[1]
	key, value, ok := MapInfo(table)
	if !ok || !scalarLoopValueType(function, table) || !nonnullAlgorithmCallback(predicate) {
		return fmt.Errorf("Map predicate requires a copyable Map and a proven non-null callback")
	}
	params, result, callable := FunctionInfo(predicate.Type)
	captures := e.Arguments[2:]
	n := len(captures)
	if !callable || result != TypeBool || len(params) < n+1 || len(params) > n+2 ||
		params[n] != value || len(params) == n+2 && params[n+1] != key {
		return fmt.Errorf("Map predicate must have type (value[, key]) => boolean")
	}
	for i, capture := range captures {
		if params[i] != capture.Type || !scalarLoopValueType(function, capture.Type) {
			return fmt.Errorf("Map predicate captures must be copyable values matching the callback")
		}
	}
	want := table
	if e.Op == "map-partition" {
		want = RecordType([]RecordField{{Name: "accepted", Type: table}, {Name: "rejected", Type: table}})
	}
	if e.Type != want {
		return fmt.Errorf("Map predicate result must match the input Map type")
	}
	return nil
}

func emitCPPMapPredicate(e Expression, args []string) string {
	var out strings.Builder
	// Preserve the receiver before staging the callback and its environment.
	// A temporary input can give its table directly to the result.
	fmt.Fprintf(&out, "([&]() noexcept -> %s { auto kir_map_input = %s; const auto kir_map_predicate = %s; ", cppType(e.Type), args[0], args[1])
	callArgs := make([]string, 0, len(args))
	for i, capture := range args[2:] {
		name := fmt.Sprintf("kir_map_capture_%d", i)
		fmt.Fprintf(&out, "const auto %s = %s; ", name, capture)
		callArgs = append(callArgs, name)
	}
	callArgs = append(callArgs, "kir_map_item->second")
	params, _, _ := FunctionInfo(e.Arguments[1].Type)
	if len(params) == len(args) {
		callArgs = append(callArgs, "kir_map_item->first")
	}
	partition := e.Op == "map-partition"
	if partition {
		out.WriteString("decltype(kir_map_input) kir_map_rejected{}; ")
	}
	out.WriteString("for (auto kir_map_next = kir_map_input.begin(); kir_map_next != kir_map_input.end();) { const auto kir_map_item = kir_map_next++; ")
	fmt.Fprintf(&out, "if (!kir_map_predicate(%s)) ", strings.Join(callArgs, ", "))
	if partition {
		out.WriteString("kir_map_rejected.insert(kir_map_input.extract(kir_map_item)); } return {std::move(kir_map_input), std::move(kir_map_rejected)}; ")
	} else {
		out.WriteString("kir_map_input.erase(kir_map_item); } return kir_map_input; ")
	}
	out.WriteString("}())")
	return out.String()
}
