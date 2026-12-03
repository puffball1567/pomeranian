# Numeric inference for nested flatMap spreads

An unannotated `flatMap` callback can infer number literals inside inline
spread sources. Checked pieces and sibling returns establish a common
element type. Empty inline spreads contribute no elements and receive the
element type of the surrounding concatenation. Existing fixed and owning
array rules determine the resulting chunk shape.

[Pomeranian fixture](../../internal/cppfrontendtest/testdata/flat_map_nested_spreads.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/flat_map_nested_spreads_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All 11 stdout lines (130 bytes) matched with empty program stderr. Fixed and scalar calls executed once per input and in source order. The owning call ran only in its selected conditional branch. A subsequent reduction read the original Box payloads. |
| KIR | Fixed chunks retained `[4]uint8` and `[1]uint64` shapes. Conditional and block joins used owning `uint16` and `int8` chunks. Fixed input produced `[4]uint8` or `[1]int64` output. Empty spreads preserved the inferred `int64` width. |
| Static rejections | Five controls exercised an out-of-range literal, conflicting widths, a nested scalar spread, a floating literal in an integer chunk and a mixed-width spread outside `flatMap`. Each rejection emitted no KIR. |
| Kenbi | The frontend gate passed file-wide ownership, bounds and initialization for 235 translation units and 799 reported function-name entries. Generated C++ reported 86 entries, zero Red and zero unsafe vouches. Six of seven modeled memory functions were verified. The remaining flow lists `push_back` as a blocker. |
| Valgrind | The generated program recorded 22 allocations and frees at both `-O0` and `-O2`. The frontend recorded 27,613 allocations and frees on acceptance and 1,052 on an out-of-range rejection. All four runs ended with zero live bytes and zero errors. Instrumented acceptance emitted identical KIR. |
| Sanitizers | Clang and GCC UBSan passed at `-O2`. Clang ASan/UBSan passed at `-O0` and `-O2`. Standalone LSan passed outside the ptrace-restricted sandbox. |
| CLI and regressions | `pomec emit`, `check`, `build`, `run` and `fmt` passed. Formatting preserved KIR byte for byte. Thirty-seven targeted frontend tests and 11 targeted KIR tests passed. Source compiler, CLI and coverage catalog package checks passed. |

## Reproduction

```sh
export KENBI_LIBCLANG="<path-to-libclang>"
KIR_KENBI="<path-to-kenbi>" go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(FlatMapNestedSpreads.*|Kenbi)$' -count=1 -v -timeout=30m
```

Verified on Linux x86-64 with Go 1.26.10, Clang and libclang 14.0.0,
GCC 11.4.0 and Valgrind 3.18.1. Kenbi 0.3.0 was built in release mode from
`e6b445fac1e97967138475ca297cdf3b07f0d4b4`. Its executable SHA-256 was
`d8b00ee46db440565fe2a807562b91186ca51859e50b47f9fe89c0b76b5b31cc`.
The selected libclang SHA-256 was
`7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5`.
The checker source came from the verified commit archive. Local work on
fortified library calls was outside this verification.

The frontend gate used a temporary Go test overlay with a 25-minute
checker deadline. The frontend tests skipped LSan under ptrace. The
standalone run compiled the Kenbi-checked CLI output with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and
ran with `LSAN_OPTIONS=exitcode=23`.
