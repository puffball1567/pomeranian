# Mixed numeric literals in flatMap chunks

An unannotated `flatMap` callback can infer the type of a number literal
from a computed element in the same plain array chunk. The frontend checks
computed elements in the callback's lexical scope and collects numeric type
evidence across returns. It uses the existing literal range and array type
checks. A fixed chunk keeps its shape when it fits the existing storage limit.

[Pomeranian fixture](../../internal/cppfrontendtest/testdata/flat_map_mixed_literals.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/flat_map_mixed_literals_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | Eight stdout lines (109 bytes) matched with empty program stderr. The computed function ran once per input and in input order. The fixture also covers captured values, block-local values, an indexed value, Box payload reuse and the full `uint64` range. |
| KIR | The fixed chunk of three `uint8` values stays fixed inside the callback. Branches with differing shapes produce owning `uint8`, `int8`, `uint64` and `float32` chunks. Fixed input with equal chunks produces `[4]uint8`. |
| Static rejections | Five controls reject an out-of-range `uint8` literal, conflicting computed widths, an incompatible floating literal, a void operand and a mixed-width literal outside `flatMap`. These inputs emit no KIR. |
| Kenbi | The frontend gate passed file-wide ownership, bounds and initialization for 235 translation units and 794 reported function-name entries. Generated C++ reported 98 entries, zero Red and zero unsafe vouches. Six of seven modeled memory functions were verified. The remaining flow lists `push_back` as a blocker. |
| Valgrind | The generated program recorded 20 allocations and frees at both `-O0` and `-O2`. The frontend recorded 26,995 allocations and frees on acceptance and 1,019 on an out-of-range rejection. All four runs ended with zero live bytes and zero errors. The accepted program emitted identical KIR with instrumentation. |
| Sanitizers | Clang and GCC UBSan passed at `-O2`. Clang ASan/UBSan passed at `-O0` and `-O2`. Standalone LSan passed outside the ptrace-restricted sandbox. |
| CLI and regressions | `pomec emit`, `check`, `build`, `run` and `fmt` passed. Formatting preserved KIR byte for byte. Thirty-three targeted frontend tests and 11 targeted KIR tests passed. Source compiler, CLI and coverage catalog package checks passed. |

## Reproduction

```sh
export KENBI_LIBCLANG="<path-to-libclang>"
KIR_KENBI="<path-to-kenbi>" go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(FlatMapMixedLiterals.*|Kenbi)$' -count=1 -v -timeout=30m
```

Verified on Linux x86-64 with Go 1.26.10, Clang and libclang 14.0.0,
GCC 11.4.0 and Valgrind 3.18.1. The verification used Kenbi 0.3.0 built in release mode from
`e6b445fac1e97967138475ca297cdf3b07f0d4b4`, the previously verified source
revision. The executable SHA-256 was
`54b7c9b26b0a27fec915b9e9440206fd1e4a264efd8331dedf88c97523f18bed`.
The selected libclang had SHA-256
`7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5`.

The first full frontend gate attempt reached its 10-minute limit. The
passing run used a temporary Go test overlay that raised the checker
deadline to 25 minutes. The frontend tests skipped LSan under ptrace. The
standalone run compiled the Kenbi-checked CLI output with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and
ran with `LSAN_OPTIONS=exitcode=23`.
