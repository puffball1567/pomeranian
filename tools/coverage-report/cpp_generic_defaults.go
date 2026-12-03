package main

const cppGenericDefaultsScope = " Private generic named functions support trailing fixed defaults with and without rest parameters. Every private default adapter retains all declared type parameters and constraints and explicitly forwards them to its target, including parameters used only by omitted Array defaults or empty rest values. Inference uses supplied operands only; missing type evidence uses declared type defaults or requires explicit arguments, not result-context or initializer guessing. Earlier typed parameter defaults, empty Array<T> defaults, [N]T literal defaults from typed values, generic default factories, multiple parameters, constraint-preserving calls, recursion, void calls, modules and private scalar C++/C exports compose through ordinary checked KIR/templates. Twelve scalar/string families have twelve full-array observations plus equality/counts; eight integer widths check wrapping and signed/unsigned constraints against handwritten Go. Generic declarations remain universally checked: untyped T literals, owner/reference specializations, generic public/member signatures and the unresolved-generic freestanding core are not admitted by default arguments. No native ellipsis, runtime type dictionary or new KIR opcode is introduced."

func connectCPPGenericDefaults(rows []backendCapability, source bool) {
	for i := range rows {
		if rows[i].ID != "direct-functions" && rows[i].ID != "portable-generics" && !(source && rows[i].ID == "variadics") {
			continue
		}
		rows[i].Scope += cppGenericDefaultsScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/generic_defaults.cpp", "frontend/cpp/default_parameters.cpp", "frontend/cpp/check.cpp", "frontend/cpp/variadics.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/generic_defaults_test.go", "TestCPPFrontendGenericDefaults"})
	}
}
