package main

const cppArgumentContextScope = " Earlier checked operands can establish a later ordinary generic argument's full formal type. Contextual scalar widths, fixed/owning array literals (including empty/spread), nested records, callback references, typed nulls, conditional callables and rest packs compose across modules. Every parameter actually used by that formal must have evidence; unrelated unresolved parameters do not block context, and parameter names are matched exactly. Ordinary contexts do not preselect declared type defaults, inspect later operands or convert already typed variables. Explicit arguments keep priority, empty final rest packs retain their default rule, and universal generic-body checks remain in effect. Context resolution is a frontend operation and adds no KIR metadata, runtime dictionary or memory-management mode."

func connectCPPArgumentContext(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "portable-generics", "direct-functions", "arrays", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += cppArgumentContextScope
		rows[i].Scope += " A 1,280-pair twelve-type matrix compares ten complete arrays and eleven values per type with handwritten Go, preserving exact floating bits and full owning-string bytes. It checks partial parameter dependencies, T/TT names, generic forwarding, callbacks/null, nested literals, spreads/rest and copy isolation; a uint8 default still permits inferred int64(300). Sixteen effect rows require trace 12346785/eight calls when reached and zero otherwise. Twenty-seven compiler inputs cover nine accepted and eighteen normally rejected graphs."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/generic_argument_context.cpp", "frontend/cpp/generic_types.cpp", "frontend/cpp/type_parameter_defaults.cpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/all_argument_context_test.go", "TestCPPFrontendArgumentContext"})
	}
}
