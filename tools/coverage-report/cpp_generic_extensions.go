package main

const cppGenericExtensionScope = " Generic private extension functions use ordinary this parameters with inferred or explicit type arguments. Exact receiver matching infers scalar, dynamic/fixed-array, Map, function and structural-record positions, checks repeated parameters/constraints and retains full shape equality. Direct calls compose with dependent defaults, recursion and homogeneous rest packs. Const bound methods infer receiver types together with complete visible annotations, retain immutable receiver snapshots and selected types through aliases/nested captures, and use existing direct/optional default adapters. Explicit partial type lists retain ordinary declared-default rules. Generic method groups, including matching class-member and extension candidates, reject instead of receiving implicit ranking. first-class rest methods, mutable/escaping environments and broader generic ownership remain unsupported. Existing generic calls, copies and fixed KIR signatures provide representation without runtime dictionaries or manual memory operations."

func connectCPPSourceGenericExtensions(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "direct-functions", "portable-generics", "methods", "closures-function-values", "variadics":
		default:
			continue
		}
		rows[i].Scope += cppGenericExtensionScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/generic_method_receivers.cpp", "frontend/cpp/method_overloads.cpp", "frontend/cpp/generic_bound_methods.cpp", "frontend/cpp/bound_methods.cpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/generic_extension_test.go", "TestCPPFrontendGenericExtensionMethods"})
	}
}
