package main

const cppRecordCompositionScope = " Concrete copyable record intersections A & B and structural interface extends clauses compose existing value contracts. Parenthesized types, multiple named/namespace-qualified bases, forward dependencies and diamond shapes resolve through the ordinary alias/module graph. Equal canonical fields collapse once, including method signatures with different parameter labels; conflicting fields or callback contracts reject. Complete composed values support parameters/results, real stored-method dispatch, callback replacement, fixed arrays, owning dynamic-array fields, nested values, generic copies, public C++ record/callback APIs and scalar C exports. Twelve scalar/string families across 96 inputs compare complete scalar/fixed/dynamic-array values and dispatch with handwritten Go. Source composition adds no vtable, RTTI, hidden allocation or reference count; KIR receives ordinary canonical records. Limits are 32 operands per intersection chain, 16 direct named bases and 64 merged fields under existing shape/encoding bounds. Classes, owners/references/capabilities, dependent generic shapes and scalar/function intersections reject. Exact-shape assignment remains required: no implicit projection/subtyping, overload/covariance merging, declaration merging or native C++ base-class ABI is added."

func connectCPPSourceRecordComposition(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "interfaces", "named-types", "source-module-imports":
		default:
			continue
		}
		rows[i].Scope += cppRecordCompositionScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/record_intersections.cpp", "frontend/cpp/interfaces.cpp", "frontend/cpp/type_aliases.cpp", "frontend/cpp/parser.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/all_record_composition_test.go", "TestCPPFrontendRecordComposition"})
	}
}
