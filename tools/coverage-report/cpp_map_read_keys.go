package main

const cppMapReadKeyScope = " Map lookup, membership and deletion borrow stable owning string keys only for the native operation. Variables and owner-free record field paths avoid an extra key snapshot; temporary/call/index/unknown roots and owner-bearing records retain value staging. Insert/update staging, receiver effect checks, operand order and independent returned values remain unchanged. A handwritten-Go comparison covers empty/NUL/UTF-8/long keys, full array payloads, independent changes and temporary keys; a matched legacy-staging Valgrind probe measures allocator work without asserting a general throughput gain."

func connectCPPMapReadKeys(rows []backendCapability, source bool) {
	for i := range rows {
		if rows[i].ID != "maps" {
			continue
		}
		rows[i].Scope += cppMapReadKeyScope
		if source {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/maps.cpp", "frontend/cpp/records.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/map_read_keys_test.go", "TestCPPFrontendMapReadKeys"})
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/map_read_staging.go", "kir/map_emit.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/map_read_staging_test.go", "TestMapReadKeyBorrowProof"})
		}
	}
}
