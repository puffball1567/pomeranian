package main

const cppMapSnapshotsScope = " mapKeys/mapValues copy Map<K,V> into independent Array<K>/Array<V> snapshots across all 120 concrete key/value profiles. Empty, replaced and deleted maps preserve exact payload types and floating bits; no native iterators, references or boolean proxies escape. Input evaluation is once-only, output cleanup automatic, and later Map/array changes do not affect the snapshot/source. Array traversal and callbacks compose, including sorted key traversal while deleting the original map. Iteration order is unspecified, not insertion order; separate key/value arrays are not an index-paired entries API. Call/void-arrow/guard contexts may discard supported Map operations without suppressing effects. Source modules and private snapshots behind separately compiled scalar C++/C exports are verified. Native Map iterators, ordered maps, public container ABI and bounded/recoverable allocation remain pending."

func connectCPPMapSnapshots(rows []backendCapability, source bool) {
	for i := range rows {
		if rows[i].ID != "maps" && rows[i].ID != "slices" {
			continue
		}
		rows[i].Scope += cppMapSnapshotsScope
		if source {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/map_snapshots.cpp", "frontend/cpp/maps.cpp", "frontend/cpp/check.cpp", "frontend/cpp/call_expressions.hpp")
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/map_snapshots.go", "kir/map_emit.go", "kir/map_validate.go", "kir/validate_statements.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/map_snapshots_test.go", "TestMapSnapshotsValidationAndEmission"}, backendEvidence{"kir/map_snapshots_test.go", "TestMapSnapshotsRejections"}, backendEvidence{"kir/map_snapshots_test.go", "TestMapDiscardCalls"})
		}
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/map_snapshots_test.go", "TestCPPFrontendMapSnapshots"})
	}
}
