# Numeric inference for concat inside flatMap

Builtin `concat(...)` in an unannotated `flatMap` callback can infer numeric
literal types from checked operands and sibling returns. Empty operands
inherit the established element type. The same check applies inside nested
calls, conditional operands and spread sources. Concatenation uses the
existing fixed and owning array checks.

[Pomeranian fixture](../../internal/cppfrontendtest/testdata/flat_map_inferred_concat.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/flat_map_inferred_concat_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All 12 stdout lines (150 bytes) matched with empty program stderr. The fixed-producing call ran once per input, and the owning call ran only in the selected branch. |
| KIR | The `uint8` chunks of lengths two, three and four stayed fixed. The conditional join used an owning `uint16` chunk. A fixed input produced a fixed `[4]uint8` result, and a 4,097-element chunk used owning `uint8` storage. A sibling return supplied `uint64` to its maximum literal. |
| Static checks | Five rejected controls cover a narrow literal overflow, conflicting element widths, invalid arity, a nonboolean condition and a mixed-width `concat` outside `flatMap`. They produced no KIR. A declared `concat` function kept its ordinary parameter types. |
| Kenbi | The frontend gate passed file-wide ownership, bounds and initialization for 235 translation units and 800 reported function-name entries. Generated C++ reported 86 entries, zero Red, zero unsafe vouches and all six modeled memory functions verified. |
| Valgrind | The generated program recorded 23 allocations and frees at both `-O0` and `-O2`. The frontend recorded 29,320 allocations and frees on acceptance and 1,079 on an out-of-range rejection. All four runs reported zero live bytes and zero errors. Instrumented acceptance emitted identical KIR. |
| Sanitizers | Clang and GCC UBSan passed at `-O2`. Clang ASan/UBSan passed at `-O0` and `-O2`. Standalone LSan passed outside the ptrace-restricted sandbox. |
| CLI and regressions | `pomec emit`, `check`, `build`, `run` and `fmt` passed. Formatting preserved KIR byte for byte. Forty targeted frontend tests and 11 targeted KIR tests passed. Source compiler, CLI and coverage catalog package checks passed. |

## Reproduction

```sh
export KENBI_LIBCLANG="<path-to-libclang>"
KIR_KENBI="<path-to-kenbi>" go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(FlatMapInferredConcat.*|Kenbi)$' -count=1 -v -timeout=30m
```

Verified on Linux x86-64 with Go 1.26.10, Clang and libclang 14.0.0,
GCC 11.4.0 and Valgrind 3.18.1. Kenbi 0.3.0 was built in release mode from
`e6b445fac1e97967138475ca297cdf3b07f0d4b4`. Its executable SHA-256 was
`9c1862a20607466f8683660dc941f20c48082f0b917ed41c022eb64f89e02c37`.
The selected libclang SHA-256 was
`7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5`.
The checker came from the verified commit archive. The fortified library
call handling was committed upstream as `977394f` during verification.
The results above apply to the selected release build.

The frontend gate used a temporary Go test overlay with a 25-minute
checker deadline. The frontend tests skipped LSan under ptrace. The
standalone run compiled the Kenbi-checked CLI output with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and
ran with `LSAN_OPTIONS=exitcode=23`.
