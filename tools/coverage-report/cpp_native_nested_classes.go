package main

const cppNativeNestedClassesScope = " Header discovery follows public nested classes/structs and ordinary public using/typedef class aliases through constructors, members, static factories and nested scoped enums. Alias qualifiers retain lexical scope and canonical native identity; alias and canonical selection plans produce byte-identical catalogs. Ancestor access and private alias qualifiers remain enforced, while private scalar aliases in public signatures may resolve to their public value representation. Constructor-alias/member ambiguity uses explicit signature selection. Bounded external queries preserve enclosing class access trees. Source imports, inferred borrows/transfers, independent clones, separate modules and native move/lifetime comparisons compose with existing inline owners. Inherited members, class-template discovery, namespace aliases, private native owner identities and public owner ABI remain separate work."

func cppNativeNestedClassesEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/native_nested_classes_test.go", "TestCPPFrontendNativeNestedClasses"},
		{"internal/cppfrontendtest/native_nested_classes_validation_test.go", "TestCPPFrontendNativeNestedClassesCLI"},
		{"internal/cppfrontendtest/native_nested_classes_validation_test.go", "TestCPPFrontendNativeNestedClassesModules"},
		{"internal/cppfrontendtest/native_nested_classes_validation_test.go", "TestCPPFrontendNativeNestedClassesRejections"},
		{"internal/cppfrontendtest/native_nested_classes_cost_test.go", "TestCPPFrontendNativeNestedClassesNativeReference"},
	}
}
func connectCPPSourceNativeNestedClasses(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "cpp-foreign-functions", "cpp-foreign-objects", "automatic-ownership", "borrowing-aliases":
		default:
			continue
		}
		rows[i].Scope += cppNativeNestedClassesScope
		rows[i].Evidence = append(rows[i].Evidence, cppNativeNestedClassesEvidence()...)
	}
}
