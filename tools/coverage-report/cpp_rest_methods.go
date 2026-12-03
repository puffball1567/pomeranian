package main

import "strings"

const cppRestMethodScope = " Direct source static and read-only instance methods collect homogeneous trailing values into owning Array<T> parameters. Inference, explicit/partial/default type arguments, fixed leading/default arguments, empty packs and mixed Array spreads reuse ordinary packing/default adapters. Receiver evaluation precedes supplied operands and occurs once. Non-generic fixed/rest method groups select exact argument types and spread positions, distinguishing same-array-signature declarations; contextual saved references select fixed candidates only. Captured arrows can invoke direct rest methods and returned arrays retain independent value storage. Escaping rest references, generic overload groups, getter rest declarations and escaping local-rest environments, native variadic ABI and bounded storage remain unsupported. No KIR opcode, runtime dispatch dictionary or memory-policy change is added."

func connectCPPSourceRestMethods(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "direct-functions", "portable-generics", "methods", "variadics":
		default:
			continue
		}
		rows[i].Scope += cppRestMethodScope
		if rows[i].ID == "variadics" {
			rows[i].Remaining = strings.ReplaceAll(rows[i].Remaining, "member/", "")
		}
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/variadics.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/value_methods.cpp", "frontend/cpp/method_overloads.cpp", "frontend/cpp/bound_methods.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/rest_methods_test.go", "TestCPPFrontendRestMethods"})
	}
}
