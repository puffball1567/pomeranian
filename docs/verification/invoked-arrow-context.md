# Immediate arrow parameter inference verification

An immediate call can supply types for unannotated arrow parameters. The
fixture covers immutable captures, record destructuring, typed callback
arguments, nested calls, an enclosing generic parameter, typed rest calls and
spreads, optional invocation, and argument evaluation order.
[Pomeranian fixture](../../internal/cppfrontendtest/testdata/invoked_arrow_context.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/invoked_arrow_context_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All 11 stdout lines (116 bytes) matched, with empty program stderr. The output includes `uint8` wrapping and left-to-right argument evaluation before the body runs. |
| Explicit type equivalence | A separate example with an immutable capture and a rest spread emitted byte-identical KIR and C++ with inferred or explicitly annotated parameters. Formatting preserved its KIR. |
| Kenbi | File-wide ownership, bounds and initialization passed on 235 frontend translation units and 774 reported function-name entries. The generated C++ reported 89 entries, six verified modeled memory functions, zero Red and zero unsafe vouches. |
| Runtime memory | Clang and GCC UBSan passed at `-O2`, and Clang ASan/UBSan passed at `-O0` and `-O2`. Valgrind at `-O0` and `-O2` found zero live bytes and zero errors, with seven allocations and seven frees in each run. Standalone LSan passed outside the ptrace-restricted sandbox. |
| Frontend memory | Valgrind found zero live bytes and zero errors on both paths. The accepted source produced identical KIR with and without instrumentation and made 27,179 allocations and frees. The rejected arity case emitted no KIR and made 416 allocations and frees. |
| CLI and regressions | `pomec emit`, `check`, `build`, `run` and `fmt` passed. Targeted contextual-arrow, capture, default, rest, optional-call and statement terminator tests passed. |

Eight rejection cases cover too few or too many arguments, a missing fixed
argument before a rest parameter, a spread in a fixed position, an out-of-range
literal for an annotated parameter, a void operand, a mutable capture, and a
null operand without a callable context.

## Reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and Valgrind
3.18.1. Kenbi 0.2.0 was built in release mode from commit
`3c168d25d2c67392883c91e215f1eb905cb1f3fe`, excluding local checkout edits. The
executable SHA-256 was
`ea1c0686f27341db2b0feba8fe2a645b3b676a0a8d5a3f713eea62a7b7353ff2`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendInvokedArrowContext' -count=1 -v -timeout=25m
```

The test skips standalone LSan when its runtime reports ptrace interference.
The standalone run compiled the Kenbi-checked C++ with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and ran it
with `LSAN_OPTIONS=exitcode=23`.
