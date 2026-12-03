package main

const cppMutableOwnerFieldScope = " Existing mutable flat owning records support direct scalar Box payload writes and call-scoped mutable field borrows. Whole-record mutability propagates through direct/forwarded/recursive functions, preserves caller storage and yields to consumption when a function transfers its parameter. Stable read-modify-write RHS values finish before replacement; whole-record alias checks reject overlapping mutable/read uses even across distinct fields. Lazy calls, fresh Box factories, subsequent whole-record spread/transfer, nine scalar payload families, callback-local records, public C++/scalar C ABI wrappers and zero/one/two-slot checked RHS observations compose. Const roots, temporary/selected mutable bases, partial owner transfers, compound owner updates, nested owner storage and escaping mutable references remain rejected."

func connectCPPSourceMutableOwnerFields(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "automatic-ownership", "borrowing-aliases", "blocks-conditionals", "direct-functions", "returns", "aggregates", "local-bindings", "cpp-bounded-memory", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppMutableOwnerFieldScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_values.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/mutable_owner_fields_test.go", "TestCPPFrontendMutableOwnerFields"})
	}
}
