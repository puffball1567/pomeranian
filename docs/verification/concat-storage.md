# Storage management for mixed concatenation

The C++ emitter evaluates concat operands once in source order. A stable
variable or ordinary record field can be borrowed when every later operand
is read-only. It is snapshotted before a call or unknown effect. Computed
inputs stage by value, which keeps snapshots of projections that can still
denote lvalues.

When the first staged value owns a vector, its buffer becomes the result
buffer. Other private stages move their elements into it. Borrowed sources
are copied directly into the independent result. The same operation is used
for contextually typed owning array spreads. Fixed-only concat and move-only
array concat use their own emitters.

Capacity planning checks each segment against the vector's available size
before adding it. A valid total allows a single reservation, with an existing
private buffer reused when its capacity is sufficient. See
[the concat contract](../cpp-mixed-concat.md).

## Executed verification

| Check | Result |
| --- | --- |
| Handwritten C++ differential | All 2,689 output fields agreed across 128 signed seeds. The comparison exercised binary strings, repeated and empty operands, fixed spreads, nested arrays, boolean iterator proxies, constrained generics and effect order. |
| Compilers and sanitizers | Clang and GCC matched under UBSan at `-O2`. Clang ASan/UBSan passed at `-O0` and `-O2`. Standalone LSan matched the reference outside the ptrace-restricted sandbox. |
| Valgrind Memcheck | Both optimization levels reported 5,122 allocations and frees, zero errors and zero live bytes at exit. |
| Capacity planning | An oversized synthetic segment was rejected by the reservation helper before any growth. A valid request reserved space for eleven elements and preserved the initial two elements. Kenbi and UBSan passed. |
| Kenbi | The frontend gate checked 223 translation units and 724 reported function-name entries. The generated differential covered 55 reported entries for ownership, bounds and initialization. All six modeled memory functions were verified, with zero Red findings and zero unsafe vouches. |
| Public CLI | `pomec check`, `pomec build` and `pomec run` passed on the allocation workload. Both executable paths printed `24704`. |

The focused regressions covered fixed and mixed concat, storage transfers,
checked self-assignment, compiler commands and the source coverage report.
Sandboxed LSan subtests were skipped on the ptrace diagnostic. The standalone
LSan run covers the new differential.

## Allocation probe

At `-O0`, each of 64 iterations concatenated borrowed 128-, 64- and
128-element string arrays, then appended a fixed one-element suffix to
a temporary 65-element string array. The control changed only the concat
emitter back to staging by value and copying each segment into the output.
Both variants printed `24704` and Valgrind found zero errors and zero live
bytes at exit.

| Emitter | Allocations | Allocated bytes |
| --- | ---: | ---: |
| Copy staging | 50,709 | 6,467,268 |
| Borrow and move staging | 25,557 | 2,889,284 |

The new emitter removed 25,152 allocations, a 49.6% reduction for this
workload.

## Checker and reproduction

Verification used Linux x86-64, Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and
Valgrind 3.18.1. Kenbi 0.2.0 was built from commit
`1686e14292e96c52175e969286cd3b7f88b5fc6e`. The checker SHA-256 was
`043ec5dfc87b4aaf2153303216fec8cac5d0422a2af760aff78f43e0b017d034`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(ConcatStorage|MixedConcat|ArrayConcatDifferential|CollectionStorageMoves|CheckedSelfEdits)$' \
  -count=1 -v -timeout=25m
go test -buildvcs=false ./kir \
  -run '^Test(CPPDynamicConcatStaging|MixedConcat.*|DynamicArrayConcatValidation|DynamicConcat.*)$' -count=1
```

The [machine-readable record](concat-storage.json) captures tool, fixture
and result identities.
