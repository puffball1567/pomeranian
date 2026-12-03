# Checked owning-array insertion

`values.insertAt(index, item, ...)` and
`arrayInsertAt(values, index, item, ...)` return `{ok, value}` for a
copyable `Array<T>`. They accept one to 64 items of the exact element type
and signed or unsigned integer positions from zero through the length.
Position zero works for an empty array, and the length appends.

The receiver, index and items evaluate exactly once in source order.
An invalid position or a result exceeding the native vector's maximum size
returns an independent value with the original contents and `ok: false`.
The emitter checks the position before narrowing it to an iterator offset
and uses one range insertion for the staged items. Assigning the result
back to the receiver can reuse its storage when the other operands cannot
observe the old binding. [Array method contract](../cpp-checked-value-methods.md#array-methods)

## Executed verification

| Check | Result |
| --- | --- |
| Handwritten C++ differential | All 1,218 output fields agreed. The workload covers 131 signed positions, all eight fixed-width integer types, empty arrays, end insertion, nested owning values, byte preservation and boolean arrays. |
| Evaluation and typing | Calls occurred once and in order on a hit, miss and discarded call. Eight invalid source forms were rejected. A native CLI run accepted 64 inserted items and printed `64`. |
| Native memory checks | Clang and GCC agreed under UBSan at `-O2`. Clang ASan and UBSan agreed at `-O0` and `-O2`. Valgrind reported 438 allocations and frees at each optimization level, with zero errors and zero live bytes at exit. Standalone LSan agreed outside the ptrace-restricted sandbox. |
| Kenbi | The frontend gate checked 224 translation units and 726 reported function-name entries. The generated differential covered 59 reported entries for ownership, bounds and initialization. All six modeled memory functions were verified, with zero Red findings and zero unsafe vouches. |
| Native entry points | `pomec check`, `pomec build` and `pomec run` passed. CMake compiled the new translation unit. |

Focused KIR, Map, sequence replacement, checked self-assignment, compiler
command and coverage-report regressions passed. Sandboxed LSan subtests
were skipped on the ptrace diagnostic. The standalone LSan run covers the
new differential.

## Allocation probe

The `-O0` workload inserted 64 long strings one at a time into a
128-element string array, assigning each checked result back to the
receiver. The control replaced only the receiver move with a copy in the
generated C++. Both programs printed `192`.

| Generated code | Allocations | Allocated bytes |
| --- | ---: | ---: |
| Copy control | 10,539 | 1,740,993 |
| Storage reuse | 204 | 105,697 |

The optimized version removed 10,335 allocations, a 98.1% reduction for
this workload. Both runs had zero errors and zero live bytes at exit.

## Checker and reproduction

Verification used Linux x86-64, Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and
Valgrind 3.18.1. Kenbi 0.2.0 was built from commit
`1686e14292e96c52175e969286cd3b7f88b5fc6e`. The checker SHA-256 was
`208c1e2f1832cdae8850f02012668d03cdb1747d42ad49c8c5a4817b7c376fdb`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendCheckedArrayInsert' -count=1 -v -timeout=25m
go test -buildvcs=false ./kir \
  -run '^Test(DynamicArrayInsert.*|CPPCheckedAssignmentMoves)$' -count=1
```

The [machine-readable record](checked-array-insert.json) includes tool,
fixture and result identities.
