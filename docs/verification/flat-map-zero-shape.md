# Fixed zero-length chunks inside flatMap

A checked `[0]T` return supplies both the type and the zero length
for otherwise untyped empty chunks. This applies in conditional and
block callbacks. Fixed inputs can keep fixed results when all chunks
share the same fixed extent. Conditional evaluation and effects still
run for zero-length chunks.

[Pomeranian fixture](../../internal/cppfrontendtest/testdata/flat_map_zero_shape.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/flat_map_zero_shape_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All 12 stdout lines (75 bytes) matched with empty program stderr. The selected branch still called its zero-length producer, including for a fixed result of length zero. Box payloads remained available for a subsequent reduction. |
| KIR | Fixed input produced `[2]uint8` after concatenation and `[0]uint8` for an entirely empty result. Ordinary owning input and Box input used fixed callback chunks of `[0]string` and `[0]uint8`. The owning callback branch retained an owning `uint8` chunk. |
| Static checks | Five controls rejected entirely untyped returns, conflicting conditional and block widths, numeric overflow and an empty literal outside contextual `flatMap`. They emitted no KIR. |
| Kenbi | The frontend gate checked ownership, bounds and initialization file-wide for 235 translation units and 804 reported function-name entries. Generated C++ reported 86 entries, zero Red and zero unsafe vouches. Six of seven modeled memory functions were verified. The remaining flow lists `push_back` as a blocker. |
| Valgrind | The generated program recorded 11 allocations and frees at both `-O0` and `-O2`. The frontend recorded 20,393 allocations and frees on acceptance and 1,232 on rejection. All four runs ended with zero live bytes and zero errors. Instrumented acceptance emitted identical KIR. |
| Sanitizers | Clang and GCC UBSan passed at `-O2`. Clang ASan/UBSan passed at `-O0` and `-O2`. Standalone LSan passed outside the ptrace-restricted sandbox. |
| CLI and regressions | `pomec emit`, `check`, `build`, `run` and `fmt` passed. Formatting preserved KIR byte for byte. Fifty targeted frontend tests and 11 targeted KIR tests passed. Source compiler, CLI, Kenbi gate and coverage catalog package checks passed. |

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang and libclang 14.0.0,
GCC 11.4.0 and Valgrind 3.18.1. Kenbi 0.3.0 was built in release mode from
`5d27c495e4eda9f4c7f3117d05869d95314539d1`, the
[verified baseline](flat-map-member-concat.md#checker-and-reproduction).
The executable SHA-256 was
`477f012baf832618c848bd715ca7242b59ba8560ea51ad678d3fad19d7d17b51`.
The selected libclang SHA-256 was
`7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5`.
The verification used the committed checker source. Local libclang resource
directory discovery is outside this verification.

```sh
export KENBI_LIBCLANG="<path-to-libclang>"
KIR_KENBI="<path-to-kenbi>" go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(FlatMapZeroShape.*|Kenbi)$' -count=1 -v -timeout=30m
```

The frontend gate used a temporary Go test overlay with a 25-minute checker
deadline. The frontend test skipped LSan under ptrace. The standalone run
compiled Kenbi-checked CLI output with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and ran
with `LSAN_OPTIONS=exitcode=23`.
