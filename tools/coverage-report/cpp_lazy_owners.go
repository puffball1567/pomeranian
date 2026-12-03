package main

const cppLazyOwnersScope = " Value conditionals and boolean short circuit support direct Box/BoundedBox variables observed or passed to checked calls. Guards finish before the chosen branch; unchosen branches do not run. Branch-aware ownership joins permit alternative mutable borrows and alternative consuming calls while marking an owner unavailable after any possible consumption. Reinitialization remains valid; const mutation, live-reference conflicts, same-call aliases and unordered enclosing conflicts still reject. Scalar, string, fixed/dynamic-array and record snapshots, comparable generic calls, callback-local owners, separate public C++/scalar C ABI wrappers and checked zero/one-slot pools compose. Owner-valued conditional results, temporary/field/native-owner conditional operands, conditional references and general owner backedges remain outside this extension. Structured value selection and native boolean lazy operators implement the flow without runtime join bookkeeping or user lifetime annotations."

func connectCPPSourceLazyOwners(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "automatic-ownership", "borrowing-aliases", "blocks-conditionals", "direct-functions", "portable-generics", "aggregates", "closures-function-values", "cpp-bounded-memory", "c-abi-exports", "local-bindings":
		default:
			continue
		}
		rows[i].Scope += cppLazyOwnersScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/owned_values.cpp", "frontend/cpp/bounded_boxes.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/lazy_owners_test.go", "TestCPPFrontendLazyOwners"})
	}
}
