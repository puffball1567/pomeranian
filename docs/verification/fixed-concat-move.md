# Private string storage in fixed array concatenation

Fixed array concatenation stages its operands once in source order.
String elements from a private temporary or snapshot move into the
result. Borrowed operands supply independent string copies. This applies
to a single concatenation and to chains grouped by the C++ emitter.

[Pomeranian fixture](../../internal/cppfrontendtest/testdata/fixed_concat_move.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/fixed_concat_move_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All seven stdout lines (317 bytes) matched with empty program stderr. Producers ran once in order, including the zero-length one. Replacing a result element left the original borrowed array intact. |
| Generated C++ | The fixture emitted five private move sites and two borrowed operands. The emitter unit check confirmed that borrowed elements are copied and a source evaluated before a later call uses a private snapshot. Baseline and updated KIR were identical. |
| Kenbi | The frontend gate checked ownership, bounds and initialization file-wide for 235 translation units and 804 reported function-name entries. Generated C++ had 75 entries and all six modeled memory functions verified, with zero Red and zero unsafe vouches. |
| Sanitizers | Clang and GCC UBSan passed at `-O2`. Clang ASan/UBSan passed at `-O0` and `-O2`. Standalone LSan passed outside the ptrace-restricted sandbox. |
| CLI and regressions | `pomec emit`, `check`, `build`, `run` and `fmt` passed. Formatting preserved KIR byte for byte. Sixty-nine frontend tests, 13 KIR tests and three fail-stop observer tests passed. Source compiler, CLI, Kenbi gate and coverage catalog package checks passed. |
| Fail-stop test harness | The first regression run exposed a declaration being rewritten as a call in the test-local observer. After preserving the declaration, concat, spread, general fail-stop and nullable function controls exited through the observer. A separate Kenbi-checked UBSan probe confirmed normal process exit with status 86 and empty stderr. |
| Public compiler matrix | Quickstart, modules and native strings passed `check` and produced matching legacy, file and stdout emissions for C++ and KIR. The client using both generated library headers matched handwritten C++. Ten paths rejected Red. C++ emit, KIR emit, `check`, `build`, `run` and `test` each rejected both missing reports and unsafe vouches while preserving existing artifacts. |

| Clang optimization | Baseline allocations | Updated allocations | Baseline bytes | Updated bytes |
| --- | ---: | ---: | ---: | ---: |
| `-O0` | 32 | 27 | 77,895 | 77,727 |
| `-O2` | 32 | 27 | 77,895 | 77,727 |

Valgrind counted allocations over one fixture execution including runtime
initialization. All four runs reported zero live bytes and zero errors.

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang and libclang 14.0.0,
GCC 11.4.0 and Valgrind 3.18.1. The Kenbi 0.3.0 release-mode binary came
from `836c0de9053590dc27fdf676a902d96514320cef`. Its SHA-256 was
`e009f91e8aca4ffd38391ca062314894323e7a3232519741aeac5ad9e1c15804`.
The selected libclang SHA-256 was
`7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5`.

Since the [previous baseline](flat-map-member-concat.md), Kenbi can locate
Clang's builtin headers beside the loaded libclang. It also recognizes
selected C library functions declared in system headers as nonthrowing.
The upstream exception fixture reported exactly one `LEAK_ON_THROW`,
from its ordinary program function. It was checked statically.

```sh
export KENBI_LIBCLANG="<path-to-libclang>"
KIR_KENBI="<path-to-kenbi>" go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(FixedConcatMove|ConcatFusion|ConcatStorage|ArrayReads|ArrayConcatTraps|ArraySpreadTraps|FailStopTraps|FunctionValueTrap|NativeStringArrays.*|Kenbi)$' -count=1 -v -timeout=30m
go test -buildvcs=false ./kir -run '^TestCPPArrayRead' -count=1 -v
go test -buildvcs=false ./testsupport/nativefailstoptest -count=1 -v
python3 scripts/verify-compiler-commands.py --driver "<path-to-pomec>" \
  --bindings "<path-to-pomeranian-bindings>" --kenbi "<path-to-kenbi>" \
  --report "<path-to-report.json>"
```

Both builds in the allocation comparison used the same frontend,
checker, source and C++ flags. The comparison build restored the previous
fixed concat emitter through a temporary Go overlay. Both builds used
the existing concat grouping and emitted identical KIR. Both C++ outputs
passed Kenbi before compilation.

The public missing-report and unsafe-vouch controls forwarded the actual
checker's failing static positive controls. For an otherwise successful
invocation, they emitted no report or added a vouch to the report.

The frontend gate used a temporary Go test overlay with a 25-minute checker
deadline. The frontend tests skipped LSan under ptrace. The standalone run
compiled Kenbi-checked CLI output with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and ran
with `LSAN_OPTIONS=exitcode=23`.
