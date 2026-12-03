package main

const cppBoundedObservationScope = " Direct boxHas and boxReadChecked accept BoundedBox constructors, factories and selected whole owners, returning independent boolean/checked snapshots without wrapper functions. Existing move joins and inferred consuming parameters remain active; mutable updates still require a stable writable variable. Nine concrete payload families compose with lazy guards, callbacks, fixed arrays, source modules and private scalar C ABI wrappers. Checked observation results participate in ordered value-call/arithmetic staging without copying the move-only receiver. Native boolean chains retain full-expression temporary lifetime; arrays containing temporary bounded owners instead snapshot each element in its own full expression before moving values into final storage. Structured conditional guards end before their branch, and callbacks/callee consumption release at their ordinary scope boundaries. Zero/one/two-slot comparisons check all flags/values, factory traces and zero live slots after calls. Missing capacities, moved/borrowed inputs, conflicting aliases, partial owner fields and temporary mutation remain rejected. Strict freestanding and public owner ABI restrictions are unchanged."

func connectCPPSourceBoundedObservations(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "automatic-ownership", "borrowing-aliases", "blocks-conditionals", "direct-functions", "returns", "aggregates", "closures-function-values", "cpp-bounded-memory", "c-abi-exports", "local-bindings":
		default:
			continue
		}
		rows[i].Scope += cppBoundedObservationScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/bounded_boxes.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/bounded_observations_test.go", "TestCPPFrontendBoundedObservations"})
	}
}
