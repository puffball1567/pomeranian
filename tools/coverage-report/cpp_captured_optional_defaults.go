package main

const cppCapturedOptionalDefaultScope = " Optional calls through initialized immutable captured arrows, their scope-bound alias chains, immediate arrows and saved value-method references retain trailing defaults for fixed-arity targets. Nested captured callable identities preserve their frozen environments; saved receivers retain independent value snapshots. Existing adapters evaluate supplied operands once before dependent defaults, and optional results remain void. Mutable/runtime nullable/getter-produced pointers still require full signatures; rest values, escaping/mutable environments and unsupported owner/reference signatures remain outside this scope. Saved values retain ordinary copy costs; no heap closure object or new KIR opcode is added."

func connectCPPSourceCapturedOptionalDefaults(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "direct-functions", "methods", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += cppCapturedOptionalDefaultScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/optional_capture_defaults.cpp", "frontend/cpp/optional_capture_defaults.hpp", "frontend/cpp/capture_lower.cpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/captured_optional_test.go", "TestCPPFrontendCapturedOptionalDefaults"})
	}
}
