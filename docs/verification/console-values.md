# Mixed console output verification

The fixture prints all eight fixed-width integer types, booleans, binary32
and binary64, and raw strings. It also exercises mixed arguments, renamed
imports, a number-constrained generic, a saved string writer, and local
shadowing. [Pomeranian fixture](../../internal/cppfrontendtest/testdata/console_values.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/console_values_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | 239 stdout bytes and 27 stderr bytes matched. Both programs preserved NUL, byte 255 and literal percent signs. The float output included binary32 `0.1`, a 17-digit binary64 value, negative zero, signed infinities and `nan`. |
| Write failure | With stderr directed to Linux `/dev/full`, both side-effecting arguments ran exactly once in order and the write returned `false`. |
| Kenbi | File-wide ownership, bounds and initialization passed for 233 frontend translation units and 763 reported function-name entries. The generated C++ reported 89 names, six verified modeled memory functions, zero Red and zero unsafe vouches. |
| Runtime memory | Clang and GCC UBSan passed at `-O2`. ASan/UBSan passed at `-O0` and `-O2`. Valgrind passed at both levels on success and write failure, with three allocations, three frees, zero live bytes and zero errors in each run. Standalone LSan passed on both paths outside the ptrace-restricted sandbox. |
| Frontend memory | Valgrind reported 16,798 allocations and frees with zero live bytes and zero errors. The instrumented run emitted identical KIR. |
| CLI and regression | `pomec emit`, `check`, `build` and `run` passed. A re-export retained mixed calls, and a 64-argument call ran while a 65-argument call was rejected. The console, `as` and KIR validation regressions passed. |

The tests reject unsupported aggregates, unresolved generic types, explicit
type arguments, spread arguments and excessive arity. Numeric formatting uses
a fixed-size stack buffer. Strings and numeric segments go directly to the
selected stream after all source arguments have been evaluated.

## Reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and Valgrind
3.18.1. Kenbi 0.2.0 was built in release mode from commit
`3c168d25d2c67392883c91e215f1eb905cb1f3fe`, excluding local checkout edits. Its
executable SHA-256 was
`480c967b62751335a945cc539f269227c33c01120b29fc21b1666e6a4f2d9c01`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendConsoleValues' -count=1 -v -timeout=25m
```

The regression test skips LSan when its runtime reports ptrace interference.
The standalone LSan runs built the Kenbi-checked C++ using
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and
compared the output with `LSAN_OPTIONS=exitcode=23`.
