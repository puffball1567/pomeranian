# Collection storage transfers

KIR's C++ emitter transfers private `Map<K,V>` and `Array<T>` storage in two
cases. A terminal record or fixed-array builder can move a private binding
that appears once in a tree of builders and plain values. Immediately
adjacent final field projections can move disjoint fields from a newly
declared record. These paths use the existing C++ RAII containers.

Repeated inputs, repeated projections, subsequent mentions, borrowed
parameters and builders with calls retain copies. Move-only arrays retain
their existing lowering. This optimization preserves independent values
using ordinary KIR value fields. See [the memory policy](../memory-management.md).

## Executed checks

| Check | Result |
| --- | --- |
| Handwritten C++ differential | All 4,993 output fields matched across 384 signed seeds. The fixture exercises nested Maps and arrays, array-of-record returns, binary text, boolean arrays, `Map.take` results, repeated bindings and still-live source records. |
| Compilers and sanitizers | Clang and GCC matched under UBSan at `-O2`. Clang ASan and UBSan matched at `-O0` and `-O2`. Standalone LSan matched at `-O2` outside the ptrace-restricted sandbox. |
| Valgrind Memcheck | The generated differential performed 23,810 allocations and frees at each optimization level, with zero errors and zero live bytes at exit. |
| Kenbi | The frontend gate checked 223 translation units and 724 reported function-name entries. The generated differential checked 56 entries for ownership, bounds and initialization. All six modeled memory functions were verified, with zero Red findings and zero unsafe vouches. |
| Compiler CLI | `pomec check`, `pomec build` and `pomec run` passed on the allocation workload. |

The generated-string test harness now applies the same required Kenbi checks
before compilation and uses the shared LSan positive control. An explicit
ptrace diagnostic marks only the LSan subtest as skipped. The standalone
LSan result applies to the new differential workload.

## Allocations

A native `-O0` workload builds and reads a 128-entry integer Map and a
128-element integer Array 64 times. The control substitutes copies for the
two moves into the return record and the two moves from its field projections.
It keeps the generated loop and self-assignment code identical. Both binaries
printed `57024` and had zero errors and zero live bytes at exit.

| Generated code | Allocations | Allocated bytes |
| --- | ---: | ---: |
| Copy control | 25,666 | 1,439,744 |
| Storage moves | 9,026 | 652,288 |

The moves removed 16,640 allocations, a 64.8% reduction for this workload.

## Checker and reproduction

Verification used Linux x86-64, Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and
Valgrind 3.18.1. Kenbi 0.2.0 was built from commit
`1686e14292e96c52175e969286cd3b7f88b5fc6e`. The checker SHA-256 was
`7afeae6722221041084c981e5c30c6507f534b4ac55c7921babba4fb0579642b`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(CollectionStorageMoves|ProjectionMove.*|ReturnValueMove.*)$' \
  -count=1 -v -timeout=20m
go test -buildvcs=false ./kir -run '^TestCPP(CollectionStorageMove|ProjectionMove|ReturnValueMove)' -count=1
```

The [machine-readable record](collection-storage-moves.json) includes
input, tool and output identities.
