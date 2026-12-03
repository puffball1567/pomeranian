package main

const cppGenericArrowScope = " Anonymous functions inside generic source declarations inherit enclosing type parameters and copy/numeric constraints in declaration order. Explicit lexical type arguments survive immediate calls, fixed/owning collection callbacks, nested callbacks, scope-bound captured-callable aliases and default adapters, including body-only/phantom parameters. Private lifted functions retain normal checked value ABI and recursive copy proofs; no new opcode, runtime closure object or manual lifetime is added. Mutable/escaping capture environments and unproved any arguments remain unsupported."

func connectCPPGenericArrows(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "portable-generics", "closures-function-values", "direct-functions", "arrays", "slices", "aggregates":
		default:
			continue
		}
		rows[i].Scope += cppGenericArrowScope
		rows[i].Scope += " A 512-pair twelve-type handwritten-Go matrix compares ten complete owning arrays, a complete fixed array and five scalar observations, retaining exact floating representations and string bytes. Generic filters/map/flatMap, immutable captures, nested callables, nullable fallbacks, declaration-order/body-only type forwarding and omitted/provided defaults are exercised with separate effect and compiler-memory cases."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/generic_arrows.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/local_arrows.cpp", "frontend/cpp/capture_lower.cpp", "frontend/cpp/capture_environments.cpp", "frontend/cpp/bound_methods.cpp", "frontend/cpp/check.cpp", "frontend/cpp/generic_types.cpp", "frontend/cpp/generic_defaults.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/generic_arrows_test.go", "TestCPPFrontendGenericArrows"})
		switch rows[i].ID {
		case "portable-generics", "closures-function-values", "direct-functions", "slices":
			rows[i].Scope += " Expression and block local arrows infer results from their declared parameters and checked captures at the lexical creation site. Block returns must agree and valued paths cannot fall through. Nested arrows have independent return checks; destructuring, default adapters and collection callbacks preserve concrete KIR types."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/arrow_results.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/arrow_results_test.go", "TestCPPFrontendArrowResultInference"})
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/block_arrow_results_test.go", "TestCPPFrontendBlockArrowResultInference"})
			rows[i].Scope += " An expected function signature can supply omitted local arrow parameter and body types, including bare single parameters, destructuring, and typed callbacks with earlier generic argument evidence. Array callbacks obtain element, index, comparator and accumulator types before capture lowering. Unresolved contexts, wrong arities and conflicting explicit annotations reject."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/arrow_arguments.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/arrow_context_test.go", "TestCPPFrontendArrowParameterContext"})
			rows[i].Scope += " Immediate arrow calls infer omitted parameter types from their fixed operands and retain the declared type of any rest parameter. Checked operands stay in source order, including optional calls and existing immutable capture lowering."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/invoked_arrow_context_test.go", "TestCPPFrontendInvokedArrowContext"})
			rows[i].Scope += " A known immediate-call result types expression and block returns, including narrow literals, dynamic arrays, records and returned callables. Explicit result annotations retain precedence and optional calls remain void."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/invoked_arrow_result_test.go", "TestCPPFrontendInvokedArrowResultContext"})
			rows[i].Scope += " A required callable signature supplies the arrow result context even when every parameter is explicit. This applies to typed locals and arrays, function returns, ordinary and default arguments, and existing scope-bound captures."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/callback_result_context_test.go", "TestCPPFrontendCallbackResultContext"})
		}
	}
}
