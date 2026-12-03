package main

const cppOptionalSourceScope = " Direct optional source instance/extension calls and statically named/static rest calls share ordinary overload selection, generic inference, explicit/default type arguments, dependent defaults and rest packing. Fixed/rest groups retain exact type/arity/spread rules. Getter/function-field precedence and null argument suppression remain intact; receivers and operands evaluate once in source order. Optional calls discard results with normal automatic cleanup. Private fixed-ABI references consume packed arrays without exposing first-class rest function values. Runtime pointers do not gain rest/default provenance, and variadic foreign ABI, generic overload groups, owner/lifetime function signatures and bounded packing remain unsupported. No KIR opcode, runtime dictionary or manual memory policy is added."

func connectCPPSourceOptionalSourceCalls(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "direct-functions", "portable-generics", "methods", "variadics", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += cppOptionalSourceScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/optional_source_calls.cpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/optional_source_test.go", "TestCPPFrontendOptionalSourceCalls"})
	}
}
