package main

func connectCPPMapPairs(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "maps", "slices", "range-loops", "aggregates", "methods", "direct-functions", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += " mapPairs(table) and table.pairs() return an independently owned Array<[K,V]> snapshot. mapFromPairs accepts exactly two positional elements and reconstructs a Map with last-duplicate replacement in input order. Direct for (const [key,value] of table) takes the same once-evaluated pair snapshot as explicit mapPairs iteration. Nested value patterns, holes, mutable local bindings, loop control, callbacks, modules and owning result copies use the ordinary checked value rules. KIR tests cover 320 conversion signatures; source transport covers all 120 scalar key/value profiles, with 21 selected native profiles compared to handwritten Go using full associated values and raw floating bits."
		if source {
			rows[i].Implementation = append(rows[i].Implementation,
				"frontend/cpp/map_entries.cpp", "frontend/cpp/range_snapshots.cpp",
				"frontend/cpp/range_lower.cpp", "frontend/cpp/collection_methods.cpp", "frontend/cpp/check.cpp")
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/map_entries.go", "kir/map_emit.go", "kir/map_validate.go")
			rows[i].Evidence = append(rows[i].Evidence,
				backendEvidence{"kir/map_pairs_test.go", "TestMapPairsValidationAndEmission"},
				backendEvidence{"kir/map_pairs_test.go", "TestMapPairsRejections"})
		}
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/map_pairs_test.go", "TestCPPFrontendMapPairsTransport"},
			backendEvidence{"internal/cppfrontendtest/map_pairs_test.go", "TestCPPFrontendMapPairs"},
			backendEvidence{"internal/cppfrontendtest/map_pairs_test.go", "TestCPPFrontendMapPairsEffects"},
			backendEvidence{"internal/cppfrontendtest/map_pairs_integration_test.go", "TestCPPFrontendMapPairsModules"},
			backendEvidence{"internal/cppfrontendtest/map_pairs_integration_test.go", "TestCPPFrontendMapPairsCLI"},
			backendEvidence{"internal/cppfrontendtest/map_pairs_validation_test.go", "TestCPPFrontendMapPairsRejections"},
			backendEvidence{"internal/cppfrontendtest/map_pairs_validation_test.go", "TestCPPFrontendMapPairsCompilerMemory"})
	}
}
