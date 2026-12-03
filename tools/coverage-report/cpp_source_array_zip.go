package main

func connectCPPSourceArrayZip(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "slices", "aggregates", "maps", "methods", "portable-generics", "automatic-ownership":
		default:
			continue
		}
		rows[i].Scope += " Fixed and owning arrays can zip heterogeneous copyable values into ordered positional pairs, with a checked equal-length variant. Unzip splits those pairs into two owning arrays. The pair representation composes with Map snapshots and reconstruction. Stable operands can be borrowed and private inputs can transfer their values."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/array_zip.cpp", "frontend/cpp/collection_methods.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/array_zip_test.go", "TestCPPFrontendArrayZip"})
	}
}
