# Checked insertion of an array segment

`values.insertAllAt(index, items)` and
`arrayInsertAllAt(values, index, items)` insert a same-element fixed array
or `Array<T>` in ascending element order. Valid positions run from zero
through the receiver length. An empty segment succeeds at a valid position.
Failure returns the original contents with `ok: false`.

The compiler checks both the position and the resulting length before
inserting. It evaluates the receiver, index and segment once in source
order. The result owns its storage. A stable segment can be borrowed
through insertion, and a computed segment can move its staged elements.
When the receiver itself is also the segment, its old contents remain
available until insertion completes. [Array method contract](../cpp-checked-value-methods.md#array-methods)

## Executed verification

| Check | Result |
| --- | --- |
| Handwritten C++ differential | All 1,215 output fields agreed. The workload covered 131 signed positions, the unsigned maximum, zero-length segments, nested owning values, binary strings, boolean arrays, and direct self-insertion. |
| Evaluation and typing | Receiver, index and segment ran once in order on hits, misses and discarded calls. A generic call inserted 70 elements in one segment. Seven invalid segment forms were rejected. |
| Native memory | Clang and GCC agreed under UBSan at `-O2`. ASan and UBSan agreed at `-O0` and `-O2`. Valgrind reported 310 allocations and frees at both optimization levels, with zero errors and zero live bytes at exit. Standalone LSan agreed outside the ptrace-restricted sandbox. |
| Kenbi | The frontend gate checked 224 translation units and 727 reported function-name entries. The generated differential covered 60 reported entries for ownership, bounds and initialization. All six modeled memory functions were verified, with zero Red findings and zero unsafe vouches. |
| CLI | `pomec check`, `pomec build` and `pomec run` passed. The contextual empty receiver and mixed-array spread smoke program printed `42`. |

Focused regressions covered single-item insertion, checked self-assignment,
concatenation, Map edits, native CLI commands and the source coverage report.
Sandboxed LSan subtests were skipped on the ptrace diagnostic. The separate
LSan run covers the new differential.

## Allocation probe

The `-O0` workload inserted a stable segment of four long strings 64 times
into a 128-element string array. Each result was assigned back to the
receiver. The control used copies for both the receiver and the segment.
Both programs printed `384`.

| Generated code | Allocations | Allocated bytes |
| --- | ---: | ---: |
| Copy control | 17,104 | 2,752,421 |
| Receiver reuse and borrowed segment | 402 | 134,949 |

This workload removed 16,702 allocations, a 97.6% reduction. Both runs had
zero errors and zero live bytes at exit.

## Checker and reproduction

Verification used Linux x86-64, Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and
Valgrind 3.18.1. Kenbi 0.2.0 was built from commit
`1686e14292e96c52175e969286cd3b7f88b5fc6e`. The checker SHA-256 was
`704673d0690787b5d203a51410afe8459093c8f77dafca19202f69f51a0cbe7f`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendCheckedArrayInsert' -count=1 -v -timeout=25m
go test -buildvcs=false ./kir \
  -run '^Test(DynamicArrayInsert.*|CPPCheckedAssignmentMoves)$' -count=1
```

The [machine-readable record](checked-array-insert-all.json) records the
fixtures, checker and result identities.
