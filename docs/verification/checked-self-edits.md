# Storage reuse for checked self-assignments

An assignment such as `values = values.with(index, item).value` can move
the destination's old storage into the checked operation. The returned field
then becomes the new value of that destination. The same rule covers checked
writes on fixed arrays with owning elements, owning arrays and byte strings.
It also covers array `pop`, `shift` and `removeAt`, and Map `take` when
the assignment selects the remainder.

The destination must be an owned binding, and the other operands must be
read-only and independent of the old destination. Calls and operands that
read the old destination keep the existing snapshot. An out-of-range edit
still returns the original contents. Saved copies keep their own storage.

Array extraction stages the receiver by value before evaluating the index.
When an extracted element owns heap storage, the private buffer transfers that
element into the checked result before erasing it. Boolean elements still
produce ordinary value results. See [checked collection methods](../cpp-checked-value-methods.md)
and [sequence access](../cpp-sequence-access.md).

## Executed checks

| Check | Result |
| --- | --- |
| Handwritten C++ differential | All 3,631 output fields matched across 259 signed indices and the additional evaluation-order cases. The workload covers signed limits, misses, fixed and owning arrays, exact byte strings, boolean arrays, saved values and calls that observe the old receiver. |
| Native compilers and sanitizers | Clang and GCC matched under UBSan at `-O2`. Clang ASan and UBSan matched at `-O0` and `-O2`. Standalone LSan matched at `-O2` outside the ptrace-restricted sandbox. |
| Valgrind Memcheck | Both optimization levels used 4,678 allocations and frees, with zero errors and zero live bytes at exit. |
| Kenbi | Before compilation, the frontend gate checked 223 translation units and 724 reported function-name entries. The generated workload covered 55 reported entries for ownership, bounds and initialization. All six modeled memory functions were verified, with zero Red findings and zero unsafe vouches. |
| Public CLI | `pomec check`, `pomec build` and `pomec run` passed on the allocation workload. Both executable paths printed `256`. |

## Allocation probe

The `-O0` workload starts with a 128-element string array, a 64-byte
string and a 128-entry integer Map. Each of 64 loop iterations replaces one
array element, writes one byte and removes one Map entry. The control replaces
just the three receiver moves with copies in the generated C++.

| Runtime | Allocations | Allocated bytes |
| --- | ---: | ---: |
| Copy control | 14,833 | 1,178,954 |
| Storage reuse | 273 | 100,362 |

Both variants returned `256` and had zero errors and zero live bytes at exit.
The three moves removed 14,560 heap allocations, a 98.2% reduction for this
workload.

## Checker and reproduction

Verification used Linux x86-64, Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and
Valgrind 3.18.1. Kenbi 0.2.0 was built from commit
`1686e14292e96c52175e969286cd3b7f88b5fc6e`. The checker SHA-256 was
`cce84e7acc813cf69cfc7cded897135d67dc1c570fb6fc6a2f8b6ca54d2aad8e`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(CheckedSelfEdits|DynamicExtract|MapEdit.*|SequenceWrite.*|CollectionStorageMoves)$' \
  -count=1 -v -timeout=25m
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./kir \
  -run '^Test(CPPCheckedAssignmentMoves|DynamicArrayAssignmentMove|DynamicExtract.*|Map.*|SequenceWriteKIR)$' -count=1
```

The [machine-readable record](checked-self-edits.json) includes input,
checker and output identities.
