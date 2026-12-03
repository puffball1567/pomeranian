package main

const cppGenericDeferScope = " Nonthrowing generic direct void functions can be deferred with concrete or universally copy-bounded captured value types. Inferred/explicit type arguments, constrained equality, default adapters, multiple type parameters, typed empty rest packs and spread registration reuse ordinary checked calls/templates. KIR validates type-argument arity, constraints and existing resource-specialization rules before substituting the callee capture signature; only independent supported snapshots and value/read-borrow parameter modes are accepted. A generic read borrow refers to the guard's owned copy during invocation, never to the original binding across scopes. Twelve scalar/string families across 96 inputs compare registration snapshots, lengths and equality/NaN behavior with handwritten Go; fixed/record/class arguments, ordered defaults, loop/unwind cleanup, modules and private scalar C++/C exports compose. Unresolved T-dependent captures without a universal copy bound remain rejected rather than assuming every future specialization is a safe snapshot."

func connectCPPGenericDefer(rows []backendCapability, source bool) {
	for i := range rows {
		if rows[i].ID != "direct-functions" && rows[i].ID != "portable-generics" && !(source && rows[i].ID == "variadics") {
			continue
		}
		rows[i].Scope += cppGenericDeferScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/deferred_calls.cpp", "frontend/cpp/check.cpp", "frontend/cpp/class_types.cpp")
		if !source {
			rows[i].Implementation = append(rows[i].Implementation, "kir/deferred_calls.go")
		}
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/deferred_generics_test.go", "TestCPPFrontendDeferredGenerics"})
	}
}
