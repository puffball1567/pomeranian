# Checked byte-string sizing verification

`repeatBytes`, `padStartBytes`, and `padEndBytes` make owned byte-string
results with an explicit output byte limit. Direct methods and `std/text`
wrappers share the same checked KIR operations. See
[byte-string sizing](../cpp-text-sizing.md).

## Results

| Check | Result |
| --- | --- |
| Handwritten C++ differential | 1,280 combinations of input, pattern, size and limit, plus boundary and evaluation-order cases, matched across 11,540 output fields. Each result was compared by success flag, exact length and all bytes. |
| Limits and ownership | Exact-fit and over-limit outputs, negative operands, empty patterns, empty input, embedded NUL, invalid UTF-8 and a repetition whose requested size would overflow 64 bits were exercised. The failure returned an empty string without reserving output storage. |
| ASan and UBSan | Matched the handwritten reference at `-O0` and `-O2` with no diagnostics. |
| Valgrind Memcheck | Matched the reference at both optimization levels with no leaks or errors. The frontend's module smoke test also produced byte-identical KIR with zero live bytes and errors at exit. |
| Standalone LeakSanitizer | Matched the reference at `-O2` outside the ptrace-restricted sandbox. |
| Negative tests | Nine invalid source calls were rejected before native compilation. KIR validation separately rejected wrong operand or result types, arity and unrelated type arguments. |

Public `pomec check`, `build` and `run` passed on a program combining
named imports and direct methods. The generated differential fixture had
six modeled memory functions, all verified, with ownership, bounds and
initialization checked across 113 reported function-name entries. Kenbi
reported zero Red findings and zero unsafe vouches. It checked all 223
frontend translation units with 723 reported function-name entries before
native compilation.

The standard-text transport and native matrix, text transform example
and matrices, UTF-8 transport, and public compiler command regressions
passed. LSan cases in the sandbox were skipped on its ptrace diagnostic.
The standalone run covers the new differential workload.

## Checker and reproduction

Verification used Linux x86_64, Clang 14.0.0, Go 1.26.10, Valgrind 3.18.1
and Kenbi 0.2.0 built from commit `1686e14292e96c52175e969286cd3b7f88b5fc6e`.
The checker SHA-256 was
`23bcbc753ef26b0a4efa327101431728fda92bc74dc27daa9669670be61eb16b`.

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendTextSizing' -count=1 -v -timeout=15m
go test -buildvcs=false ./kir -run '^TestTextSizingKIR$' -count=1
```

The [machine-readable record](text-sizing.json) includes source,
tool, output and regression report hashes.
