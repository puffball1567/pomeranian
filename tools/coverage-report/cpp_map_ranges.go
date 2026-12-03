package main

const cppMapRangeScope = " Source new Map<K,V>(entries) accepts exactly one matching entry Array, with contextual empty/nonempty record literals and aliases; declared key/value types remain checked and duplicates retain last-entry replacement. Direct for-of over Map<K,V> yields independent {key,value} records from a once-evaluated entry snapshot, so deleting/replacing the original table cannot invalidate traversal. Mutable bindings, patterns, nested/labeled jumps, early return, modules and private scalar C++/C exports compose under existing ownership rules. Direct Map tuple loops select owning positional pair snapshots. Array/string indexed entries retain ordinal positions. Direct Map .entries() tuple loops require an explicit pairs snapshot, while named and record-pattern entries loops use their named fields. All 120 profiles lower to byte-identical KIR as explicit mapFromEntries/mapEntries; 21 native profiles cover every key/value family. These are source conveniences over existing typed KIR operations and while lowering, not live native iterators, insertion-order guarantees, new public ABI types or bounded/recoverable allocation."

func connectCPPMapRanges(rows []backendCapability, source bool) {
	for i := range rows {
		if rows[i].ID != "maps" && rows[i].ID != "range-loops" {
			continue
		}
		rows[i].Scope += cppMapRangeScope
		if source {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/map_initialization.cpp", "frontend/cpp/range_snapshots.cpp", "frontend/cpp/range_lower.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/check.cpp", "frontend/cpp/call_expressions.hpp")
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/map_entries.go", "kir/map_emit.go", "kir/map_validate.go")
		}
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/map_ranges_test.go", "TestCPPFrontendMapRanges"})
		if source && rows[i].ID == "range-loops" {
			rows[i].Remaining = "Native iterators/views, Unicode iteration, default bindings, general ownership-bearing loop backedges and user-defined iterator protocols."
		}
	}
}
