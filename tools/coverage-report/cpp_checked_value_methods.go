package main

const cppCheckedValueMethodScope = " Nine direct Map methods (get/set/has/delete/keys/values/entries/pairs/merge) and six checked Array methods (read/write/append/pop/shift/removeAt) reuse established value operations. Map entries return owning key/value records usable in named or record-destructured for-of loops; Array entries retain indexed tuple iteration. Map updates and Array editing return independent values without mutating receivers. Missing keys, out-of-range positions and empty extraction return checked records; read/write also accept fixed arrays. Static signature checks cover ten Map key and twelve value families; selected runtime profiles compare complete values with handwritten Go. Nullable callbacks, nested owning snapshots, receiver/operand order and separately compiled clients retain existing checks. Builtin saved/optional/explicit-type calls, floating Map keys and broader owner signatures remain unsupported."

func connectCPPSourceCheckedValueMethods(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "slices", "maps", "methods", "direct-functions", "portable-generics", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += cppCheckedValueMethodScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/collection_methods.cpp", "frontend/cpp/range_lower.cpp", "frontend/cpp/maps.cpp", "frontend/cpp/map_entries.cpp", "frontend/cpp/dynamic_arrays.cpp", "frontend/cpp/dynamic_extract.cpp", "frontend/cpp/checked_array_access.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/checked_value_methods_test.go", "TestCPPFrontendCheckedValueMethods"})
	}
}
