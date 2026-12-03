# Type inference for empty concatenations inside flatMap

An entirely empty concatenation can remain untyped while the frontend
checks later operands and other returns of an unannotated `flatMap`
callback. A known array element type resolves that concatenation.
The same rules cover free calls, method chains, spreads and conditional
branches. Empty pieces preserve evaluation of their subexpressions.

[Pomeranian fixture](../../internal/cppfrontendtest/testdata/flat_map_empty_concat.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/flat_map_empty_concat_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All 10 stdout lines (85 bytes) matched with empty program stderr. Empty conditional pieces preserved the condition's effects. The string-producing call ran only in the selected return path, and the original Box payloads remained available for reduction. |
| KIR | The integer chain on fixed input produced `[2]int64`, the string chain produced `[2]string` chunks, and the spread produced `[1]int64` chunks. Boolean conditional and string block returns joined into owning chunks. |
| Static checks | Five controls rejected entirely untyped returns, invalid free-call and method arity, incompatible widths, and an empty concatenation outside `flatMap` with no local type evidence. They emitted no KIR. |
| Kenbi | The frontend gate checked ownership, bounds and initialization file-wide for 235 translation units and 802 reported function-name entries. Generated C++ reported 84 entries, zero Red and zero unsafe vouches. Six of seven modeled memory functions were verified. The remaining flow lists `push_back` as a blocker. |
| Valgrind | The generated program recorded 15 allocations and frees at both `-O0` and `-O2`. The frontend recorded 22,028 allocations and frees on acceptance and 916 on rejection. All four runs ended with zero live bytes and zero errors. Instrumented acceptance emitted identical KIR. |
| Sanitizers | Clang and GCC UBSan passed at `-O2`. Clang ASan/UBSan passed at `-O0` and `-O2`. Standalone LSan passed outside the ptrace-restricted sandbox. |
| CLI and regressions | `pomec emit`, `check`, `build`, `run` and `fmt` passed. Formatting preserved KIR byte for byte. Forty-eight targeted frontend tests and 11 targeted KIR tests passed. Source compiler, CLI, Kenbi gate and coverage catalog package checks passed. |

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang and libclang 14.0.0,
GCC 11.4.0 and Valgrind 3.18.1. Kenbi 0.3.0 was built in release mode from
`5d27c495e4eda9f4c7f3117d05869d95314539d1`, the
[verified baseline](flat-map-member-concat.md#checker-and-reproduction).
The executable SHA-256 was
`8ed3941e3251226f281cbc0ae2deb8fe286e28e7f84d9499e511af2575990d65`.
The selected libclang SHA-256 was
`7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5`.
The verification used the committed checker source. Local libclang resource
directory discovery is outside this verification.

```sh
export KENBI_LIBCLANG="<path-to-libclang>"
KIR_KENBI="<path-to-kenbi>" go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(FlatMapEmptyConcat.*|Kenbi)$' -count=1 -v -timeout=30m
```

The frontend gate used a temporary Go test overlay with a 25-minute checker
deadline. The frontend test skipped LSan under ptrace. The standalone run
compiled Kenbi-checked CLI output with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and ran
with `LSAN_OPTIONS=exitcode=23`.
