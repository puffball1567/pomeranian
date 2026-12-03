# Nested array concatenation in generated C++

The C++ emitter groups nested array concatenations over builtin scalar
and string values. The combined operation uses the existing operand order,
snapshot checks, and result storage rules. It expands groups within the
64-operand limit and keeps other expressions, including conditionals, as
separate operands.

[Pomeranian fixture](../../internal/cppfrontendtest/testdata/concat_fusion.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/concat_fusion_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All nine stdout lines (230 bytes) matched with empty program stderr. The trace covered ordered calls, evaluation of an empty producer, string input independence, ordered Box mutations, and a fixed `flatMap` callback. |
| Generated C++ | Fixed concat result constructions fell from four to two and owning concat reserve calls fell from five to two. KIR emission was identical before and after. The unit checks cover source-order staging, the 64-operand boundary, and separate record and Box operations. |
| Kenbi | The frontend gate checked ownership, bounds and initialization file-wide for 235 translation units and 804 reported function-name entries. The generated artifact had 82 entries and all 10 modeled memory functions verified, with zero Red and zero unsafe vouches. |
| Sanitizers | Clang and GCC UBSan passed at `-O2`. Clang ASan/UBSan passed at `-O0` and `-O2`. Standalone LSan passed outside the ptrace-restricted sandbox. |
| CLI and regressions | `pomec emit`, `check`, `build`, `run` and `fmt` passed. Formatting preserved KIR byte for byte. Fifty-one frontend tests and 13 KIR tests passed. The mixed-concat compiler memory regression checked 22 accepted and rejected sources under ASan/UBSan and Valgrind. Source compiler, CLI, Kenbi gate and coverage catalog package checks also passed. |

| Clang optimization | Baseline allocations | Combined allocations | Baseline bytes | Combined bytes |
| --- | ---: | ---: | ---: | ---: |
| `-O0` | 29 | 27 | 77,633 | 77,553 |
| `-O2` | 28 | 26 | 77,625 | 77,545 |

Valgrind counted allocations across one execution of the fixture, including
runtime initialization. Every allocation was freed in all four runs.
Each run reported zero live bytes and zero errors.

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang and libclang 14.0.0,
GCC 11.4.0 and Valgrind 3.18.1. Kenbi 0.3.0 was built in release mode from
`5d27c495e4eda9f4c7f3117d05869d95314539d1`, the
[verified baseline](flat-map-member-concat.md#checker-and-reproduction).
The executable SHA-256 was
`5ded2810cb76b6a4ff8f94aeaa2f41d7bc76a66a24d619e9374d040e0c1e5a91`.
The selected libclang SHA-256 was
`7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5`.
The checker build used the committed source.

```sh
export KENBI_LIBCLANG="<path-to-libclang>"
KIR_KENBI="<path-to-kenbi>" go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(ConcatFusion|ConcatStorage|MixedConcat|ArrayReads|Kenbi)$' -count=1 -v -timeout=30m
go test -buildvcs=false ./kir -run '^TestCPPConcatFusion' -count=1 -v
```

For the allocation comparison, both binaries used the same source, frontend,
checker, and C++ flags. The baseline Go build overlaid `emit_cpp_expression.go`
with the single call to `fuseCPPConcat` removed. The resulting KIR files were
identical. Both generated C++ files passed Kenbi before native compilation.

The frontend gate used a temporary Go test overlay with a 25-minute checker
deadline. The frontend tests skipped LSan under ptrace. The standalone run
compiled Kenbi-checked CLI output with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and ran
with `LSAN_OPTIONS=exitcode=23`.
