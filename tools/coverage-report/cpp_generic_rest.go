package main

const cppGenericRestScope = " Generic direct rest functions accept explicit type arguments or exact element inference from fixed arguments, trailing values and Array spreads. Empty literal spreads provide no inference evidence; explicit arguments or a fixed T value allow empty rest arrays. Constraint-preserving forwarding, multiple type parameters, recursion, contextual narrow literals, discarded/void-arrow calls, concrete value-aggregate specializations and private generic helpers behind source-module/scalar C++/C exports use ordinary checked KIR calls. No native ellipsis or new KIR opcode is introduced. Twelve scalar/string families have ten complete-array and one equality-count observations per input against handwritten Go variadic functions; separate traces check once-only left-to-right argument evaluation. This does not add result-context inference, overload ranking, nested containers, owning/reference elements or bounded allocation."

func connectCPPGenericRest(rows []backendCapability, source bool) {
	for i := range rows {
		if rows[i].ID != "portable-generics" && !(source && rows[i].ID == "variadics") {
			continue
		}
		rows[i].Scope += cppGenericRestScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/rest_inference.cpp", "frontend/cpp/variadics.cpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/generic_rest_test.go", "TestCPPFrontendGenericRest"})
	}
}
