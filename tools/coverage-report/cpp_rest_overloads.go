package main

import "strings"

const cppRestOverloadsScope = " Ordinary non-generic overload groups admit rest candidates alongside fixed candidates. Viability uses required fixed slots, accepted arity and spread position; exact actual types narrow candidates left to right, with context only when survivors agree. Rest values use the element type; dynamic spreads match the full Array type and fixed spreads match its exact element type. Selected arguments are checked once before ordinary rest packing, preserving left-to-right effects and lazy unreached calls. Matching source parameter vectors are distinct when one declaration is fixed and the other rest; duplicate same-mode signatures reject. Contextual function references select fixed candidates only. Defaults, named/default/namespace imports, alias forwarding and star diamonds retain defining targets and default evaluation. Twelve scalar/string families across 96 inputs compare ten full arrays each with handwritten Go; separate traces check head/value/spread calls once in order. KIR receives fixed calls/owned arrays without a new opcode or runtime dispatch dictionary. Empty or equally matching calls reject ambiguity; there is no fixed-over-rest priority, conversion ranking or result-directed call selection. Generic/native overload groups, escaping rest function values and public native variadic APIs remain unsupported. Existing 64-segment and allocation/profile limits are unchanged."

func connectCPPSourceRestOverloads(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "direct-functions", "variadics", "closures-function-values", "source-module-imports":
		default:
			continue
		}
		rows[i].Scope += cppRestOverloadsScope
		rows[i].Remaining = strings.ReplaceAll(rows[i].Remaining, "generic/rest overload groups", "generic overload groups")
		rows[i].Remaining = strings.ReplaceAll(rows[i].Remaining, "Overloaded/member/constructor/arrow rest declarations", "Generic-overloaded/member/constructor/arrow rest declarations")
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/rest_overloads.cpp", "frontend/cpp/function_overloads.cpp", "frontend/cpp/source_overloads.cpp", "frontend/cpp/source_module_visibility.cpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/all_rest_overloads_test.go", "TestCPPFrontendRestOverloads"})
	}
}
