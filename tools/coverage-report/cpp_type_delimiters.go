package main

const cppTypeDelimitersScope = " Compact type-closing boundaries compose with assignment and arrows (Array<int64>=..., Array<int64>=>...) and nested explicit call arguments such as Identity<Array<int64>>(...). Whitespace, comments and newlines at those type boundaries preserve checked KIR. Type parsing consumes individual closers; value parsing reconstructs only source-adjacent >=, >> and >>=, preserving integer widths/precedence and scalar/indexed/record/mixed update targets. Source offsets, string/template text, class/module lowering and constant extents are retained. This changes syntax only, not allowed nested container shapes, generic aliases, ownership or KIR/backend operations."

func connectCPPSourceTypeDelimiters(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "maps", "portable-generics", "closures-function-values", "named-types", "direct-functions":
			rows[i].Scope += cppTypeDelimitersScope
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/lexer.cpp", "frontend/cpp/operators.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/value_writes.cpp", "frontend/cpp/call_statement_lower.cpp", "frontend/cpp/constant_extents.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/type_delimiters_test.go", "TestCPPFrontendTypeDelimiters"})
		}
	}
}
