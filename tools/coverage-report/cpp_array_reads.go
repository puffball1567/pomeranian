package main

const cppArrayReadScope = " Read-only fixed concat, repeat/slice and fixed/owning flat avoid redundant input snapshots for stable variables and ordinary record-field paths. Internal const references remain inside one transformation and results retain independent value ownership. Calls, checked index/read results, temporary/conditional roots, owner-bearing record projections and unknown later evaluations retain snapshots; declared foreign effects do not prove alias freedom. Callback algorithms retain their snapshots. No source syntax, KIR opcode, public ownership mode, manual lifetime or ABI is added."

func connectCPPArrayReads(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "slices", "aggregates", "portable-generics":
		default:
			continue
		}
		rows[i].Scope += cppArrayReadScope
		if source {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/array_flat.cpp", "frontend/cpp/array_build.cpp", "frontend/cpp/arrays.cpp", "frontend/cpp/check.cpp")
			rows[i].Scope += " A 512-pair twelve-type handwritten-Go matrix compares eight complete fixed arrays and six owning arrays across stable paths, temporaries, calls, checked reads, conditionals and loops, preserving exact floating bits and every string byte. Sixteen effect rows require trace 12345655/eight calls when reached, zero otherwise. A separate 64-cycle allocator probe covers long-string output allocations and empty results under Clang O0/O2 and GCC; sanitizer/Valgrind value checks run without allocator interposition. This expands implementation efficiency, not language completion."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/all_array_reads_test.go", "TestCPPFrontendArrayReads"})
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/array_read_staging.go", "kir/array_flat.go", "kir/dynamic_array_flat.go", "kir/array_build.go", "kir/array_concat.go", "kir/foreign_effects.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/array_read_staging_test.go", "TestCPPArrayReadOperandProof"}, backendEvidence{"kir/array_read_staging_test.go", "TestCPPArrayReadLowering"})
		}
	}
}
