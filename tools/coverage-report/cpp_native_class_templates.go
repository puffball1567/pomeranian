package main

const cppNativeClassTemplatesScope = " Native C++ class-template owners carry an ordered structured type/value specialization: closed scalar/string/fixed-array/direct scoped-enum type arguments and representable fixed-integer/bool constants, at most sixteen arguments. Explicit [] preserves C++ Name<> distinctly from an ordinary Name. Source aliases, binding-prelude transport, KIR canonical identity, actual constructor/member-pointer types and native ownership traits use the same instantiated class. Copyable native classes such as std::array can inhabit the noncopyable language owner; source moves still invalidate the old binding. No per-object heap wrapper, runtime type dictionary or reference count is added. General class discovery, nonmovable/throwing classes, reference-valued members, source class templates and canonical native alias/default equivalence remain separate work."

func cppNativeClassTemplatesEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/native_class_templates_00_preflight_test.go", "TestCPPFrontendNativeClassTemplatesPreflight"},
		{"internal/cppfrontendtest/native_class_templates_test.go", "TestCPPFrontendNativeClassTemplates"},
		{"internal/cppfrontendtest/native_class_templates_validation_test.go", "TestCPPFrontendNativeClassTemplateShapes"},
		{"internal/cppfrontendtest/native_class_templates_validation_test.go", "TestCPPFrontendNativeClassTemplateRejections"},
		{"internal/cppfrontendtest/native_class_templates_validation_test.go", "TestCPPFrontendNativeClassTemplateCompilerMemory"},
		{"internal/cppfrontendtest/native_class_templates_allocations_test.go", "TestCPPFrontendNativeClassTemplateAllocations"},
		{"internal/cppfrontendtest/native_class_templates_traits_test.go", "TestCPPFrontendNativeClassTemplateTraits"},
		{"internal/cppfrontendtest/native_class_templates_copyable_test.go", "TestCPPFrontendNativeClassTemplateCopyable"},
		{"internal/cppfrontendtest/native_class_templates_cli_test.go", "TestCPPFrontendNativeClassTemplatesCLI"},
	}
}

func connectCPPSourceNativeClassTemplates(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "cpp-foreign-objects", "portable-generics", "named-types", "automatic-ownership":
		default:
			continue
		}
		rows[i].Scope += cppNativeClassTemplatesScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/native_class_templates.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/type_aliases.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppNativeClassTemplatesEvidence()...)
	}
}
