package main

const cppSwitchJoinsScope = " Switch case bodies may consume and reinitialize scalar Box, flat owning-record and bounded owners. Availability after dispatch joins every normal and explicit/conditional break exit; any possibly consumed owner stays unavailable unless all reaching paths reinitialize it. Returning, throwing and loop-continue paths do not reach that continuation. Fallthrough body entry joins direct dispatch with its predecessor state, while subject/labels use the stable pre-dispatch state. A missing default retains the no-match path. Nested loop/switch breaks are isolated, case locals end before the next case, and caller consume inference/live-view/partial-move/restoring loop backedges and try boundaries remain enforced. Prior moves followed by exhaustive reinitialization, dynamic labels, callbacks, iteration-local transfers, private C++/C ABI clients and zero/one/two-slot reuse compose across nine Box/record payload families. General availability-weakening loop fixpoints and exceptional ownership joins, escaped/rebound views and task control values remain outside scope."

func connectCPPSourceSwitchJoins(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "automatic-ownership", "borrowing-aliases", "blocks-conditionals", "switches", "while-loops", "for-loops", "loop-jumps", "direct-functions", "returns", "aggregates", "local-bindings", "cpp-bounded-memory", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppSwitchJoinsScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/control_flow.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/switch_joins_test.go", "TestCPPFrontendSwitchJoins"})
	}
}
