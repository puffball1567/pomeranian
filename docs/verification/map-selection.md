# Map key selection verification

`pick` and `omit` accept fixed arrays or owning arrays of the Map's key type.
Each returns an independent Map and evaluates the receiver before the key
array. The compiler borrows a `pick` receiver when the key expression is
read-only. It retains the source value before evaluating calls or unknown
effects. A self-assigned `omit` can reuse storage when the key expression
cannot observe the moved table. See [Map methods](../cpp-checked-value-methods.md#map-methods).

## Results

| Check | Result |
| --- | --- |
| Handwritten C++ differential | 169 numeric key pairs and the additional boundary, ownership and evaluation-order cases produced 5,596 identical outputs. The independent reference uses `std::map` and tests selection by membership. |
| Type coverage | Fixed and owning key arrays, inferred empty lists, spreads, duplicate and absent keys, signed and unsigned bounds, boolean storage, binary byte strings, nested owning values, constrained integer keys and a scoped native enum with deleted STL hash/equality specializations. |
| ASan and UBSan | Matched the handwritten reference at `-O0` and `-O2` with no diagnostics. |
| Valgrind Memcheck | Matched the reference at both optimization levels with no leaks or errors. The frontend produced byte-identical KIR with zero live bytes and errors at exit. |
| Standalone LeakSanitizer | Matched the reference at `-O2` outside the ptrace-restricted sandbox. The generated C++ was byte-identical after strengthening the KIR operand validation. |
| Negative tests | Nine invalid source calls were rejected before native compilation. KIR separately rejected scalar keys, incompatible key arrays, changed result types and unrelated type arguments. |

The public `pomec check`, `build` and `run` commands passed with the new
operations. The generated differential fixture had six modeled and six
verified memory functions, zero Red findings and zero unsafe vouches.
File-wide ownership, bounds and initialization covered 57 reported
function-name entries. The frontend gate covered 221 translation units
and 721 reported function-name entries before native compilation.
The existing Map differential, Map-pair transport and rejection tests,
enum key policy and compiler command regressions passed.

## Allocation check

The workload selected keys `[2, 2, 40]` from a 512-entry integer Map 128
times. A comparison build changed the selection's receiver binding from
`const auto&` to `auto` in the generated C++. Both builds printed `5376`.
Valgrind measured cumulative heap allocations for each process.

| Receiver binding | Allocations | Allocated bytes |
| --- | ---: | ---: |
| Borrowed | 904 | 116,752 |
| Copied | 66,568 | 2,243,600 |

Both runs had zero errors and zero live bytes at exit. The machine-readable
record includes the probe source and generated unit hashes.

## Checker and reproduction

Verification used Linux x86_64, Clang 14.0.0, Go 1.26.10, Valgrind 3.18.1 and
Kenbi 0.2.0 built from commit `1686e14292e96c52175e969286cd3b7f88b5fc6e`.
The checker SHA-256 was
`7eb1841ad1a4a17708ce3f58623ce7fdae2075c2e66695f4827b8facd9ad15dc`.

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendMapSelection' -count=1 -v -timeout=15m
go test -buildvcs=false ./kir -run 'MapSelectionKIR|MapOmitAssignmentStaging' -count=1
```

See the [machine-readable record](map-selection.json) for fixture, tool
and output hashes.
