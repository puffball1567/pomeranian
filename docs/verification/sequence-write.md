# Checked sequence replacement verification

`with(index, value)` replaces a relative position in a copyable fixed array,
owning array or byte string. String `write(index, byte)` uses nonnegative
positions. Both preserve the receiver's type and length. The generated
C++ stages the receiver before the index and replacement, then edits its
private result after checking the position. See [checked replacement](../cpp-sequence-access.md#checked-replacement).

## Results

| Check | Result |
| --- | --- |
| Handwritten C++ differential | 514 signed-index cases and additional boundary and ownership cases matched across 6,222 output fields. The comparison covered all eight integer index types, fixed arrays, boolean arrays, nested owning values, empty inputs, embedded NUL and exact byte results. |
| Evaluation order | Effects ran once in receiver, index, replacement order on a hit, a miss and a discarded result. A failed update returned the receiver's contents with `ok: false`. |
| ASan and UBSan | Matched the handwritten reference at `-O0` and `-O2` with no diagnostics. |
| Valgrind Memcheck | Matched the reference at both optimization levels with no leaks or errors. A frontend smoke test produced byte-identical KIR with zero live bytes and errors at exit. |
| Standalone LeakSanitizer | Matched the reference at `-O2` outside the ptrace-restricted sandbox. |
| Freestanding | A budget of four scalar leaves admitted the checked result with its `ok` flag and three array elements. A result budget of three was rejected. An optimized runtime-index core had no undefined symbols and matched four independent cases, including both negative hits and misses. |
| Negative tests | Nine invalid source calls were rejected before native compilation. KIR tests rejected invalid metadata, arity, expected result shapes and operand types. |

`pomec check`, `build` and `run` passed on a smoke program that combines
array and string replacement. The generated differential had six modeled
memory functions, all verified, and 59 function-name entries checked for
ownership, bounds and initialization. Kenbi reported zero Red findings and
zero unsafe vouches. The frontend gate checked all 223 translation units and
724 function-name entries before native compilation.

The existing collection fallback and checked sequence access regressions
passed, along with the public compiler command suite. The sandbox skipped
LSan cases on its ptrace diagnostic. The standalone run covers the new
differential workload.

## Checker and reproduction

Verification used Linux x86_64, Clang 14.0.0, Go 1.26.10, Valgrind 3.18.1
and Kenbi 0.2.0 from commit `1686e14292e96c52175e969286cd3b7f88b5fc6e`.
The checker SHA-256 was
`54481b89ea208ead0185498cc2c16b815df7d3bede40366942dca849b18db05c`.

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendSequenceWrite' -count=1 -v -timeout=15m
go test -buildvcs=false ./kir -run '^TestSequenceWriteKIR$' -count=1
```

The [machine-readable record](sequence-write.json) includes tool, input,
output and regression hashes.
