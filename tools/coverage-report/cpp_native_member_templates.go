package main

const cppNativeMemberTemplateScope = " Explicit reviewed catalogs select native instance-member template specializations with closed type arguments and typed integer/boolean constants on ordinary or closed class-template owners. Exact specialized member-pointer targets retain const/mutable and &/&& receiver categories, scalar snapshots, borrowed/consuming native arguments and directly initialized owner results. Ordinary overloads cannot replace an explicit template target; C++ checks constraints, noexcept, deleted declarations and default trailing template arguments. Source helper inference, composition and separate modules retain automatic ownership. Full Go payload/tag/lifetime comparisons and a C++ reference retain existing consuming-receiver boundaries. Automatic member-template discovery, constructor-template selectors, explicit empty method<> selection and public owner ABI remain separate work."

func cppNativeMemberTemplateEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/native_member_templates_test.go", "TestCPPFrontendNativeMemberTemplates"},
		{"internal/cppfrontendtest/native_member_templates_composition_test.go", "TestCPPFrontendNativeMemberTemplateCompositions"},
		{"internal/cppfrontendtest/native_member_templates_composition_test.go", "TestCPPFrontendNativeMemberTemplateModules"},
		{"internal/cppfrontendtest/native_member_templates_reference_test.go", "TestCPPFrontendNativeMemberTemplateReference"},
		{"internal/cppfrontendtest/native_member_templates_validation_test.go", "TestCPPFrontendNativeMemberTemplateRejections"},
		{"internal/cppfrontendtest/native_member_templates_validation_test.go", "TestCPPFrontendNativeMemberTemplateSignatureGuards"},
		{"internal/cppfrontendtest/native_member_templates_cli_test.go", "TestCPPFrontendNativeMemberTemplateCLI"},
	}
}
func connectCPPSourceNativeMemberTemplates(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "cpp-foreign-functions", "cpp-foreign-objects", "generics", "automatic-ownership", "borrowing-aliases", "returns":
		default:
			continue
		}
		rows[i].Scope += cppNativeMemberTemplateScope
		rows[i].Evidence = append(rows[i].Evidence, cppNativeMemberTemplateEvidence()...)
	}
}
