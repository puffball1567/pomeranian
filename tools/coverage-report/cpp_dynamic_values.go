package main

const cppDynamicValuesScope = " Dynamic-array conditional results use a once-only boolean condition and exactly one value branch; concrete scalar/string families and declared Array<T> wrappers return independent copies, including contextual empty literals, nested choices and callback chunks. Ownership-bearing conditional trees remain rejected until lifetime joins are modeled. Default one-argument dynamic sorting accepts the ten concrete integer/boolean/string families, uses native total value ordering and sorts only an independent copy. Floats require an explicit comparator/key and unconstrained generic default ordering is rejected. These operations do not introduce shared views, escaping proxies, public vector ABI or bounded allocation."

func connectCPPSourceDynamicValues(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "slices" && rows[i].ID != "blocks-conditionals" {
			continue
		}
		rows[i].Scope += cppDynamicValuesScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/dynamic_collections.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/dynamic_values_test.go", "TestCPPFrontendDynamicValues"})
	}
}

func connectCPPBackendDynamicValues(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "slices" && rows[i].ID != "blocks-conditionals" {
			continue
		}
		rows[i].Scope += cppDynamicValuesScope
		rows[i].Implementation = append(rows[i].Implementation, "kir/conditional_expression.go", "kir/dynamic_sort_default.go", "kir/dynamic_collections.go")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/conditional_dynamic_test.go", "TestSelectDynamicArrayRoundtrip"}, backendEvidence{"kir/conditional_dynamic_test.go", "TestSelectDynamicArrayRejections"}, backendEvidence{"kir/dynamic_sort_default_test.go", "TestDynamicDefaultSortValidationAndEmission"}, backendEvidence{"kir/dynamic_sort_default_test.go", "TestDynamicDefaultSortRejections"}, backendEvidence{"internal/cppfrontendtest/dynamic_values_test.go", "TestCPPFrontendDynamicValues"})
	}
}
