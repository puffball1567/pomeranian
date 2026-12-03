package main

const cppAggregateGenericScope = " Whole symbolic fixed arrays and structural records can instantiate opaque comparable parameters when every recursive leaf has a declared comparability proof. The shared comparability predicate applies to constrained call arguments and aggregate equality; owners, references, callbacks, dynamic containers, unknown parameters and unproved empty-array elements remain excluded from that proof. Record signatures and unconstrained defaults use a separate recursive copy proof. Dependent record type defaults may reference earlier constrained parameters, including nested records/fixed arrays and chained defaults. Owning arrays admit symbolic value-aggregate elements only after checking copy bounds across function/local/expression/callback/type-argument storage, including owning-container and function fields; direct element parameters keep their existing policy. The frontend resolves defaults to ordinary KIR type arguments with no opcode, runtime dictionary, boundary conversion or ownership exemption."

func connectCPPAggregateGenerics(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "portable-generics", "arrays", "aggregates", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += cppAggregateGenericScope
		if source {
			rows[i].Scope += " A 1,280-pair twelve-type matrix compares 23 complete values and four equality flags per type, plus explicit override results, with handwritten Go. Whole-value copies, conditionals, owning arrays, chained defaults, callbacks and re-exports retain exact float bits and full string bytes. Balanced lookahead accepts inline record/function/array type arguments while preserving relational/logical expression boundaries; eighteen native token-stream cases exercise the scanner. Sixteen effect rows require trace 132453/six calls when reached and zero calls otherwise. Twenty-four compiler inputs cover six accepted and eighteen normally rejected cases. Generic declarations/aliases and resource-bearing symbolic records remain separate work."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/type_parameter_defaults.cpp", "frontend/cpp/generic_records.cpp", "frontend/cpp/generic_types.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/generic_reference_syntax.cpp", "frontend/cpp/dynamic_array_elements.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/all_aggregate_generics_test.go", "TestCPPFrontendAggregateGenerics"})
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/generic_records.go", "kir/scalar_types.go", "kir/validate_expression.go", "kir/dynamic_array_elements.go", "kir/dynamic_array_generics.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/aggregate_constraints_test.go", "TestAggregateComparableConstraintsAndTransport"}, backendEvidence{"kir/dynamic_array_generics_test.go", "TestDynamicAggregateParameterProof"})
		}
	}
}
