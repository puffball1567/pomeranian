package main

func connectCPPSourceMapCheckedWrites(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "maps", "methods", "portable-generics", "automatic-ownership":
		default:
			continue
		}
		rows[i].Scope += " Map insertIfAbsent inserts only on a miss, replace updates only on a hit, and exchange always stores the supplied value while returning the previous value and presence flag. Each returns an owning Map, evaluates its operands once in source order, and can reuse storage in an eligible self-assignment."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/map_checked_write.cpp", "frontend/cpp/collection_methods.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/map_checked_write_test.go", "TestCPPFrontendMapCheckedWrites"})
	}
}
