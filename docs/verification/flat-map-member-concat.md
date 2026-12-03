# Numeric inference for array concat methods inside flatMap

An unannotated `flatMap` callback can infer the width of a literal receiver
of the builtin array `.concat(...)` method. The inference can use typed
arguments, nested calls, and other returns. Both call forms share the
existing fixed and owning array checks. Declared receiver methods and the
string `.concat(...)` operation keep their normal dispatch.

[Pomeranian fixture](../../internal/cppfrontendtest/testdata/flat_map_member_concat.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/flat_map_member_concat_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All 12 stdout lines (158 bytes) matched with empty program stderr. Chained calls preserved evaluation order, and only the selected branch called the owning array producer. The fixture also compares string concatenation. |
| KIR | Fixed chunks retained lengths three and five for `uint8` and length one for `uint64`. An empty receiver on fixed input produced `[4]uint8`. The conditional join and the 4,097-element chunk used owning storage. |
| Static checks | Five controls rejected an out-of-range literal, conflicting widths, missing operands, explicit type arguments on the builtin method and mixed widths outside `flatMap`. They produced no KIR. A declared `concat` method kept its `[1]int64` receiver. |
| Kenbi | The frontend gate checked ownership, bounds and initialization file-wide for 235 translation units and 800 reported function-name entries. The generated artifact had 86 entries and all six modeled memory functions verified, with zero Red and zero unsafe vouches. |
| Valgrind | The generated program recorded 23 allocations and frees at `-O0` and `-O2`. The frontend recorded 30,451 allocations and frees on acceptance and 1,072 on rejection. All four runs ended with zero live bytes and zero errors. Instrumented acceptance emitted identical KIR. |
| Sanitizers | Clang and GCC UBSan passed at `-O2`. Clang ASan/UBSan passed at `-O0` and `-O2`. Standalone LSan passed outside the ptrace-restricted sandbox. |
| CLI and regressions | `pomec emit`, `check`, `build`, `run` and `fmt` passed. Formatting preserved KIR byte for byte. Forty-nine targeted frontend tests, including native string imports, and 11 targeted KIR tests passed. Source compiler, CLI, Kenbi gate and coverage catalog package checks passed. |
| Public compiler matrix | Quickstart, modules and native strings passed `check` and produced matching C++ and KIR across legacy, file and stdout emission. A client using both generated library headers matched handwritten C++. Ten public paths rejected Red. C++ emit, KIR emit, `check`, `build`, `run` and `test` each rejected both missing reports and unsafe vouches, while preserving existing artifacts. |

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang and libclang 14.0.0,
GCC 11.4.0 and Valgrind 3.18.1. The Kenbi 0.3.0 release-mode binary
came from `5d27c495e4eda9f4c7f3117d05869d95314539d1`. Its SHA-256 was
`ad2cedb0213e26189a8ef2d0abbecb64f621e23c651769139214b6d629b9e6d8`.
The selected libclang SHA-256 was
`7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5`.

Since the [previous baseline](flat-map-numeric-inference.md), Kenbi normalizes
fortified C library builtins to the ordinary function signatures before
checking arguments. Kenbi CI also changed how it selects LLVM on Windows
and added Linux libclang profiles. The fortified C fixture produced four
`UNVALIDATED_SIZE` findings and two `INAPPROPRIATE_BOUND` findings. The
fixture is a static analysis control.

```sh
export KENBI_LIBCLANG="<path-to-libclang>"
KIR_KENBI="<path-to-kenbi>" go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(FlatMapMemberConcat.*|NativeStringArrays.*|Kenbi)$' -count=1 -v -timeout=30m
python3 scripts/verify-compiler-commands.py --driver "<path-to-pomec>" \
  --bindings "<path-to-pomeranian-bindings>" --kenbi "<path-to-kenbi>" \
  --report "<path-to-report.json>"
```

The missing-report and unsafe-vouch controls forwarded the actual checker's
static positive-control results. For otherwise successful invocations they
either returned no report or added a vouch to the report.
The frontend gate used a temporary Go test overlay with a 25-minute checker
deadline. The frontend tests skipped LSan under ptrace. The standalone run
compiled the Kenbi-checked CLI output with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and ran
with `LSAN_OPTIONS=exitcode=23`.
