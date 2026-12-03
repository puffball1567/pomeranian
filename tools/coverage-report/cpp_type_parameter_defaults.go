package main

const cppTypeParameterDefaultsScope = " Declared type parameter defaults use <T = int64> syntax. Supplied type arguments take precedence; otherwise checked operand/callback evidence wins over a declared fallback. Partial explicit lists fill omitted trailing parameters from defaults, including earlier-parameter references in direct, fixed-array and dynamic-array positions. Defaults are checked even on unused declarations: required-after-default ordering, self/forward references, constraints and resource/capability defaults reject. Concrete record/callback defaults, bare defaulted function references, result-context callback inference, empty rest packs/spreads, value-parameter default adapters, recursion and source namespace/default imports compose. KIR receives complete type-argument lists and unchanged generic declarations; C++ uses ordinary templates without runtime type dictionaries or a new memory-management mode. Twelve scalar/string families across 96 inputs compare complete values and ten arrays per family against handwritten Go; separate native callers check defining-file aliases and owned record copies. Type-dependent record/callback defaults, generic aliases/classes/methods, direct-call result-context inference and the unresolved-generic freestanding profile remain unsupported. Empty ordinary array literals still need an explicit type context; defaults do not narrow an inferred integer or coerce a mismatched value."

func connectCPPSourceTypeParameterDefaults(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "portable-generics", "direct-functions", "closures-function-values", "variadics", "source-module-imports":
		default:
			continue
		}
		rows[i].Scope += cppTypeParameterDefaultsScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/type_parameter_defaults.cpp", "frontend/cpp/generic_types.cpp", "frontend/cpp/generic_defaults.cpp", "frontend/cpp/generic_function_values.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/all_type_parameter_defaults_test.go", "TestCPPFrontendTypeParameterDefaults"})
	}
}
