# Array range edit verification

`toFilled` and `toCopiedWithin` return an independent copy of the same
fixed or owning array type. A shared signed-range normalizer clips the
positions before the C++ implementation constructs the edit iterators.
The copy follows the appropriate direction for overlapping ranges.
See [range edits](../cpp-array-copy.md#range-edits-for-fixed-and-owning-arrays).

## Results

| Check | Result |
| --- | --- |
| Handwritten C++ differential | 1,331 combinations of target, start and end with 11 positions per axis. Fixed and owning fills and copies produced 31,963 identical output values, including cases for empty arrays, boolean storage, nested owning strings, omitted bounds and argument order. |
| ASan and UBSan | The generated C++ matched at `-O0` and `-O2` with no diagnostics. |
| Valgrind Memcheck | The generated C++ matched at `-O0` and `-O2` with no leaks or errors. A frontend smoke test produced byte-identical KIR with zero bytes and errors at exit. |
| Standalone LeakSanitizer | The generated C++ matched at `-O2` outside the ptrace-restricted sandbox. |
| Freestanding | A fixed-array edit passed with an array budget of three elements and failed with a budget of two. A second core with runtime positions matched four independent cases, including overlap in both directions. Both audited objects had no undefined symbols at `-O2`. |
| Rejections | Ten bad source calls were rejected before native compilation. KIR tests rejected mismatched array shapes, operand types, arities and unrelated type arguments. |

The existing collection fallback and owning-array collection differentials
passed. Dynamic splice passed the selected transport, rejection, module,
differential, effect-order and library cases. Its compiler-memory cases
distinguish frontend rejection from a lowered Box-array call rejected by
KIR. All 19 frontend cases passed under Valgrind. The in-sandbox LSan
cases of these regressions were skipped on the
ptrace diagnostic. The standalone LSan run covers the new range-edit workload.

Public `pomec check`, `build` and `run` succeeded with the new operations.
Kenbi gated the handwritten reference and the generated C++ before native
compilation. In the generated translation unit, all six modeled memory
functions passed, with ownership, bounds, and initialization checked across
56 function-name entries. Kenbi reported zero Red findings and zero unsafe
vouches. The full frontend gate covered 220 translation units with 718
function-name entries and zero modeled memory functions. The build used Kenbi revision
`1686e14292e96c52175e969286cd3b7f88b5fc6e` (0.2.0), binary SHA-256
`92286bf04d5da3236466695c2dcf08aa5900e9c070e3b9433efb69ea09402a50`.

## Reproduce

Use Linux x86_64, Clang 14.0.0, Go 1.26.10 and Valgrind 3.18.1.

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendArrayRangeEdit' -count=1 -v -timeout=15m
go test -buildvcs=false ./kir -run '^TestArrayRangeEditKIR$' -count=1
```

The [machine-readable record](array-range-edit.json) contains the checker
and compiler identities, fixture hashes and compared output hash.
