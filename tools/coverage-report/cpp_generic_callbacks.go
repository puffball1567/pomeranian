package main

const cppGenericCallbackScope = " Generic functions accept, return, forward and invoke callbacks with constrained symbolic parameter/result slots. Recursive shape inference and substitution cover nested callbacks, fixed/owning arrays and copyable structural record slots; declaration scope and copy-value bounds are checked separately across parameters, results, locals, expressions and type arguments. Dependent callback type defaults use earlier constrained parameters and resolve to ordinary complete KIR type arguments. Defaults do not create callable constraints. Capture-free function pointers preserve value copies without a runtime dictionary or new opcode; generic function references require checked specialization. Unconstrained/capability-bearing symbolic signatures, capturing generic closures, foreign callback ABI and public native template export remain excluded."

func connectCPPGenericCallbacks(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "portable-generics", "direct-functions", "arrays", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += cppGenericCallbackScope
		if source {
			rows[i].Scope += " A 1,280-pair twelve-type matrix compares twenty-four complete values per type with handwritten Go, retaining exact float bits and full string bytes. It composes higher-order/returned callbacks, fixed and owning arrays, record value slots, dependent defaults, optional/coalesced invocation and imports/re-exports. Sixteen effect rows check trace 1231543687/ten calls when reached and zero calls otherwise; twenty-six compiler inputs cover six accepted and twenty normally rejected cases."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/generic_callbacks.cpp", "frontend/cpp/generic_types.cpp", "frontend/cpp/generic_records.cpp", "frontend/cpp/type_parameter_defaults.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/all_generic_callbacks_test.go", "TestCPPFrontendGenericCallbacks"})
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/generic_callbacks.go", "kir/function_type_uses.go", "kir/function_value.go", "kir/scalar_types.go", "kir/record_emit.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/generic_callbacks_test.go", "TestGenericCallbackConstraintsAndTransport"})
		}
	}
}
