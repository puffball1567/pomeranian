# Fixed input and owning flatMap result verification

A copyable fixed array with an `Array<T>` destination can use an inferred
`flatMap` callback that returns fixed or owning chunks. Different chunk
shapes join at `Array<T>`. Equal fixed shapes preserve their fixed type.
The generated C++ copies the fixed input once and appends each selected
chunk directly to the result. The fixed extent limit applies to the input and
any fixed chunk. The owning result can grow beyond that limit.

[Pomeranian fixture](../../internal/cppfrontendtest/testdata/fixed_flat_map_owning_context.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/fixed_flat_map_owning_context_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All 11 stdout lines (145 bytes) matched with empty program stderr. The comparison covers branch evaluation order, indexed callbacks, fixed and owning chunks, nested conditions, captured string spreads, empty input and expansion from 2,049 to 4,098 elements. |
| KIR | Six direct `array-flatMap` operations retain fixed input types. The equal-shape callback returns `[1]uint8` and the empty-input and large-output callbacks return `[2]uint8`. The incompatible conditional, destination and missing-return controls produce diagnostics. |
| Kenbi | File-wide ownership, bounds and initialization passed across 235 frontend translation units and 783 reported function-name entries. The generated C++ reported 85 entries, six of six modeled memory functions verified, zero Red findings and zero unsafe vouches. |
| Runtime memory | Clang and GCC UBSan passed at `-O2`. Clang ASan/UBSan passed at `-O0` and `-O2`. Full Valgrind recorded 54 allocations, 54 frees, zero live bytes and zero errors at each optimization level. Standalone LSan outside the ptrace-restricted sandbox passed and produced the same stdout. |
| Frontend memory | Full Valgrind found zero live bytes and zero errors on both paths. The accepted source made 24,582 allocations and frees and emitted identical KIR with and without instrumentation. The incompatible-element rejection made 1,271 allocations and frees and emitted no KIR. |
| CLI and regressions | `pomec emit`, `check`, `build`, `run` and `fmt` passed. Formatting preserved the fixture's KIR. Twenty-seven targeted frontend tests and 23 targeted KIR tests passed. The source compiler, CLI and coverage catalog package checks also passed. |

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and
Valgrind 3.18.1. Kenbi 0.2.0 was built in release mode from the verified
revision `110d873229dbe5cd7f30c88b0525ccfe9c008fcb`, which matches the
[current baseline](flat-map-select-context.md). The executable used in these
checks had SHA-256
`ab3d5b0d50b3674d89300dd78927d31e7d685a7140958c38eeb6682e7d30005c`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(FixedFlatMapOwningContext.*|Kenbi)$' -count=1 -v -timeout=30m
go test -buildvcs=false ./kir -run '^TestDynamicFlatMap' -count=1
```

The frontend test skips LSan when the runtime reports ptrace interference.
The standalone check compiled the Kenbi-checked CLI output with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak`
and ran the resulting executable with `LSAN_OPTIONS=exitcode=23`.
