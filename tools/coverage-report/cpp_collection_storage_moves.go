package main

func connectCPPSourceCollectionStorageMoves(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "automatic-ownership", "aggregates", "multiple-results", "maps", "slices":
		default:
			continue
		}
		rows[i].Scope += " Terminal value builders and adjacent final record projections can transfer independently owned Map and Array storage. Repeated uses, later observations and borrowed parameters retain their copies. The storage optimization preserves source semantics and is tested against handwritten C++."
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/collection_storage_move_test.go", "TestCPPFrontendCollectionStorageMoves"})
	}
}
