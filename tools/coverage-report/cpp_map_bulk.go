package main

const cppMapBulkScope = " mapFromArrays(keys,values) constructs a checked {ok,value:Map<K,V>} from concrete or integer-key-constrained typed Arrays: equal lengths succeed, unequal lengths return false and an empty Map without truncation, and the last duplicate key wins. mapMerge(left,right) returns an independent same-typed Map with right-side replacement. Both operations evaluate operands once in source order and preserve original arrays/tables, including strings and floating value bits. Construction uses one table insertion pass rather than repeated copy-producing mapSet calls; merge copies the left table once, borrows the right table, and inserts its entries without summing capacities. Safe whole-table self-assignment may reuse left storage only when the later operand cannot observe its old binding or invoke unknown code; self-merge keeps the required snapshot. All 120 concrete key/value profiles, mismatches, source modules, callbacks, guarded/discard calls and owner effects have executable tests. These are hosted owning operations, not native Map iterator support, allocation-failure recovery or bounded memory."

func connectCPPMapBulk(rows []backendCapability, source bool) {
	for i := range rows {
		if rows[i].ID != "maps" && rows[i].ID != "slices" {
			continue
		}
		rows[i].Scope += cppMapBulkScope
		if source {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/map_bulk.cpp", "frontend/cpp/maps.cpp", "frontend/cpp/check.cpp", "frontend/cpp/call_expressions.hpp")
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/map_bulk.go", "kir/map_emit.go", "kir/map_move.go", "kir/map_validate.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/map_bulk_test.go", "TestMapBulkValidationAndEmission"}, backendEvidence{"kir/map_bulk_test.go", "TestMapBulkRejections"}, backendEvidence{"kir/map_bulk_test.go", "TestMapBulkMoves"})
		}
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/map_bulk_test.go", "TestCPPFrontendMapBulk"})
	}
}
