package main

const cppLoopJoinsScope = " While/for/do bodies may consume and restore incoming scalar Box, flat owning-record and bounded owners. Every normal/continue backedge must preserve initially available owners; consuming return paths do not reach the continuation, while break states join the condition-false/zero-iteration state. Switch continues target their enclosing loop; nested loops replace both jump collectors. Native KIR while-conditions remain unconsuming; lowered for guard/update stages use ordinary structured ownership flow. Scoped/outer Ref freezing, constness, borrowed parameters, partial moves, caller consume inference and try/catch restrictions remain enforced. Repeated transfers, for-post/continue ordering, do-first execution, early returns/whole-owner returns, consuming breaks with scalar snapshots, callback-local loops, nine Box/record payload families, private C++/C ABI clients and zero/one/two-slot reuse compose. General availability-weakening fixpoints, path-correlated iteration proofs, task loop values, escaped/rebound views and exceptional owner joins remain outside scope."

func connectCPPSourceLoopJoins(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "automatic-ownership", "borrowing-aliases", "blocks-conditionals", "switches", "while-loops", "for-loops", "loop-jumps", "direct-functions", "returns", "aggregates", "local-bindings", "cpp-bounded-memory", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppLoopJoinsScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/for_lower.cpp", "frontend/cpp/do_lower.cpp", "frontend/cpp/control_flow.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/loop_joins_test.go", "TestCPPFrontendLoopJoins"})
	}
}
