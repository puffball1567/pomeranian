# Numeric inference for flatMap spreads

In an unannotated `flatMap` callback, a checked spread source can supply the
type of numeric literals beside it and in other returns. The frontend checks
spread sources and computed elements in the callback's lexical scope. It
uses the array concatenation rules for fixed storage, owning storage and
copyability. Numeric literals still pass through their ordinary range checks.

[Pomeranian fixture](../../internal/cppfrontendtest/testdata/flat_map_inferred_spreads.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/flat_map_inferred_spreads_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All 12 stdout lines (145 bytes) matched with empty program stderr. Scalar and spread-producing calls ran once in source order. The owning call ran only in the selected branch. Box payloads remained available for a later reduction. |
| KIR | Fixed chunks retained `[4]uint8` and `[3]uint8` shapes. Equal chunks on fixed input produced `[4]uint8`. Conditional and block joins used owning `uint16`, `int8` and `float32` chunks. A 4,098-element chunk used owning `uint8` storage. |
| Static rejections | Five controls exercised unsigned and signed range violations, conflicting element widths, spreading a scalar and a mixed-width spread outside `flatMap`. Each rejection emitted no KIR. |
| Kenbi | The frontend gate passed file-wide ownership, bounds and initialization for 235 translation units and 796 reported function-name entries. Generated C++ reported 101 entries, zero Red and zero unsafe vouches. Six of seven modeled memory functions were verified. The remaining flow lists `push_back` as a blocker. |
| Valgrind | The generated program recorded 26 allocations and frees at both `-O0` and `-O2`. The frontend recorded 32,222 allocations and frees on acceptance and 1,037 on an out-of-range rejection. All four runs recorded zero live bytes and zero errors. Instrumented acceptance emitted identical KIR. |
| Sanitizers | Clang and GCC UBSan passed at `-O2`. Clang ASan/UBSan passed at `-O0` and `-O2`. Standalone LSan passed outside the ptrace-restricted sandbox. |
| CLI and regressions | `pomec emit`, `check`, `build`, `run` and `fmt` passed. Formatting preserved KIR byte for byte. Thirty-five targeted frontend tests and 11 targeted KIR tests passed. Source compiler, CLI and coverage catalog package checks passed. |

## Reproduction

```sh
export KENBI_LIBCLANG="<path-to-libclang>"
KIR_KENBI="<path-to-kenbi>" go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(FlatMapInferredSpreads.*|Kenbi)$' -count=1 -v -timeout=30m
```

Verified on Linux x86-64 with Go 1.26.10, Clang and libclang 14.0.0,
GCC 11.4.0 and Valgrind 3.18.1. Kenbi 0.3.0 was built in release mode from
`e6b445fac1e97967138475ca297cdf3b07f0d4b4`. Its executable SHA-256 was
`4799b0007adaab88a3839e73fc2ed49de3e7967fd51847e28509f4b2a3ab9ecc`.
The selected libclang SHA-256 was
`7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5`.

The selected checker was built from the verified commit archive. Local
work on fortified library-call handling is outside this verification.
The frontend gate used a temporary Go test overlay with a 25-minute
checker deadline. The frontend tests skipped LSan under ptrace. The
standalone run compiled the Kenbi-checked CLI output with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and
ran with `LSAN_OPTIONS=exitcode=23`.
