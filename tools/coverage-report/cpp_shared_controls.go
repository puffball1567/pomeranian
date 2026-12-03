package main

const cppSharedControlScope = " Immutable scalar SharedBox/WeakBox handles compose with while/for/do bodies, integer/string/bool switches, lexical case scopes and normal/break/continue/return cleanup. Strong/weak aliases may be reassigned across iterations and cases; weak snapshots pin only the copied read, and expired control blocks retain identity until final weak cleanup. Dynamic labels observe pre-dispatch state, fallthrough ends preceding locals, switch continues retain for-update ordering, and returned aliases/rebound value parameters preserve caller isolation. Capture-free callbacks may create their own local handles. Nine payload families, separate value-only C++/C ABI clients and source-loop copy allocation counts are tested against a handwritten Go logical-strong-count model. Aggregate/container/capture/generic/public handle storage, native shared ABI, mutable/graph payloads, exceptional outer-handle joins and bounded/freestanding shared allocation remain unsupported. Sharing stays explicit and does not add reference counting to ordinary Box code."

func connectCPPSourceSharedControls(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "shared-weak-references", "automatic-ownership", "borrowing-aliases", "blocks-conditionals", "switches", "while-loops", "for-loops", "loop-jumps", "direct-functions", "returns", "aggregates", "local-bindings", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppSharedControlScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/shared_boxes.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/for_lower.cpp", "frontend/cpp/do_lower.cpp", "frontend/cpp/control_flow.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/shared_controls_test.go", "TestCPPFrontendSharedControls"})
	}
}
