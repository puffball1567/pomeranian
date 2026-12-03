package main

import "strings"

const cppRestConstructionScope = " Explicit source constructors and nongeneric extension methods collect homogeneous trailing values into owning Array<T> parameters. Empty packs, mixed dynamic/literal spreads, dependent fixed defaults, direct calls inside immutable captures and exact fixed/rest overload groups reuse existing array packing. Constructor operands/defaults precede field initializers and the selected body; initialization groups and early completed paths retain checked whole-object construction. Receiver operands run once before extension arguments. Constructor aliases, ordinary fixed parameter properties and complete fixed-reference selection compose. Rest parameter properties, escaping rest method references, native variadic ABI and bounded packing remain unsupported. Ownership and automatic cleanup are unchanged."

func connectCPPSourceRestConstruction(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "direct-functions", "methods", "variadics":
		default:
			continue
		}
		rows[i].Scope += cppRestConstructionScope
		if rows[i].ID == "variadics" {
			rows[i].Remaining = strings.ReplaceAll(rows[i].Remaining, "constructor/", "")
		}
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/parser.cpp", "frontend/cpp/variadics.cpp", "frontend/cpp/class_factories.cpp", "frontend/cpp/class_constructors.cpp", "frontend/cpp/method_overloads.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/rest_construction_test.go", "TestCPPFrontendRestConstruction"})
	}
}
