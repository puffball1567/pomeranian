# Conditional array concat receivers inside flatMap

A conditional receiver of the builtin array `.concat(...)` method in an
unannotated `flatMap` callback can infer its element type from either
branch or another concatenation operand. The receiver stays fixed when
both branches have the same fixed type. Compatible different lengths
can join into an owning array. Two empty branches use the element type
of the other operands and preserve evaluation of the condition.

[Pomeranian fixture](../../internal/cppfrontendtest/testdata/flat_map_conditional_concat.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/flat_map_conditional_concat_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All 13 stdout lines (136 bytes) matched with empty program stderr. The selected branch alone called its producer. The all-empty receiver still evaluated its condition once per input. The original Box payloads remained available for reduction. |
| KIR | Equal-width, equal-length branches kept a fixed `[3]uint8` callback chunk after concatenation. Fixed input produced `[4]uint8` and `[2]uint8` outputs. An owning branch joined to `Array<uint16>` and unequal fixed branch lengths on Box input joined to `Array<uint8>`. Conditional record receivers used their callable field. |
| Static checks | Six controls rejected overflow, incompatible widths, a nonboolean condition, explicit type arguments, a string-valued callback, and a mixed-width receiver outside `flatMap`. They emitted no KIR. |
| Kenbi | The frontend gate checked ownership, bounds and initialization file-wide for 235 translation units and 802 reported function-name entries. Generated C++ reported 85 entries, zero Red and zero unsafe vouches. Six of seven modeled memory functions were verified. The remaining flow lists `push_back` as a blocker. |
| Valgrind | The generated program recorded 19 allocations and frees at both `-O0` and `-O2`. The frontend recorded 25,145 allocations and frees on acceptance and 1,160 on rejection. All four runs ended with zero live bytes and zero errors. Instrumented acceptance emitted identical KIR. |
| Sanitizers | Clang and GCC UBSan passed at `-O2`. Clang ASan/UBSan passed at `-O0` and `-O2`. Standalone LSan passed outside the ptrace-restricted sandbox. |
| CLI and regressions | `pomec emit`, `check`, `build`, `run` and `fmt` passed. Formatting preserved KIR byte for byte. Forty-six targeted frontend tests and 11 targeted KIR tests passed. Source compiler, CLI, Kenbi gate and coverage catalog package checks passed. |

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang and libclang 14.0.0,
GCC 11.4.0 and Valgrind 3.18.1. Kenbi 0.3.0 was built in release mode from
`5d27c495e4eda9f4c7f3117d05869d95314539d1`, the
[verified baseline](flat-map-member-concat.md#checker-and-reproduction).
The executable SHA-256 was
`55a3e0222436c7f1eb4255f13224d456cd2e247bca7fa569ecb86c1c39ab176e`.
The selected libclang SHA-256 was
`7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5`.

```sh
export KENBI_LIBCLANG="<path-to-libclang>"
KIR_KENBI="<path-to-kenbi>" go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(FlatMapConditionalConcat.*|Kenbi)$' -count=1 -v -timeout=30m
```

The frontend gate used a temporary Go test overlay with a 25-minute checker
deadline. The frontend test skipped LSan under ptrace. The standalone run
compiled Kenbi-checked CLI output with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and ran
with `LSAN_OPTIONS=exitcode=23`.
