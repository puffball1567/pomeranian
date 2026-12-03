package main

const cppOwnedSpreadScope = " Structural record spread consumes supported whole owning records in source order. Final fields move from their last supplying segment; overwritten owners release automatically, including when every Box field is replaced by a copyable value. Earlier metadata snapshots, direct consuming functions and returns, lazy owner branches, nine scalar Box payloads and type-changing overrides compose without partial field moves. Checked bounded observations at zero/one/two slots retain ordered evaluation. Self-dependent assignment, reads after transfer, borrowed-owner spread, field extraction, nested owner storage and public owner ABI remain rejected."

func connectCPPSourceOwnedSpread(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "automatic-ownership", "borrowing-aliases", "blocks-conditionals", "direct-functions", "returns", "aggregates", "local-bindings", "cpp-bounded-memory":
		default:
			continue
		}
		rows[i].Scope += cppOwnedSpreadScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/records.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/owned_values.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/owned_spread_test.go", "TestCPPFrontendOwnedRecordSpread"})
	}
}
