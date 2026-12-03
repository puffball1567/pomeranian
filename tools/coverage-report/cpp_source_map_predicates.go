package main

func connectCPPSourceMapPredicates(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "maps", "methods", "closures-function-values", "automatic-ownership":
		default:
			continue
		}
		rows[i].Scope += " Map filter and partition accept a non-null boolean predicate over the value and optional key, with copyable captures. They evaluate the receiver and predicate once, visit each entry once in unspecified order, and return independent Maps. Partition transfers nodes between private tables."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/map_predicates.cpp", "frontend/cpp/collection_methods.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/map_predicates_test.go", "TestCPPFrontendMapPredicates"})
		rows[i].Scope += " Values and keys supply contextual types for Map predicate arrows and type arguments for named generic predicates. Arrows retain a boolean result context. Imported aliases, partial explicit type arguments, record destructuring and immutable captures compose with the existing non-null and exact signature checks."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/arrow_arguments.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/map_callback_context_test.go", "TestCPPFrontendMapCallbackContext"})
	}
}
