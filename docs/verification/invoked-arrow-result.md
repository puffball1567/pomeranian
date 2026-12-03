# Immediate arrow result context verification

The fixture supplies the expected type of an immediate arrow call from a typed
initializer, assignment, function return or argument position. It exercises
narrow literals, all-path block returns, empty and populated owning arrays,
a record, and a returned callable whose own parameter type is inferred. It also
covers an immutable string capture, a rest spread, a symbolic generic result,
an explicit arrow result and a standalone optional call.
[Pomeranian fixture](../../internal/cppfrontendtest/testdata/invoked_arrow_result.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/invoked_arrow_result_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All six stdout lines (92 bytes) matched, with empty program stderr. The output includes a narrow integer, array contents, a record, callable arithmetic and argument effects. |
| Explicit type equivalence | Inferred and explicitly annotated versions of a separate `uint8` block-arrow example emitted byte-identical KIR and C++. Formatting preserved its KIR. |
| Kenbi | File-wide ownership, bounds and initialization passed for 235 frontend translation units and 774 reported function-name entries. The generated C++ reported 91 entries, six verified modeled memory functions, zero Red and zero unsafe vouches. |
| Runtime memory | Clang and GCC UBSan at `-O2` and Clang ASan/UBSan at `-O0` and `-O2` passed. Full Valgrind at both optimization levels recorded 11 allocations, 11 frees, zero live bytes and zero errors per run. Standalone LSan passed outside the ptrace-restricted sandbox. |
| Frontend memory | Full Valgrind found zero live bytes and zero errors on both paths. The accepted source emitted identical KIR with and without instrumentation and made 24,277 allocations and frees. The rejected range case emitted no KIR and made 354 allocations and frees. |
| CLI and regressions | `pomec emit`, `check`, `build`, `run` and `fmt` passed. Fifteen targeted tests passed across immediate and contextual arrows, capture and default checks, rest calls, optional calls and statement terminators. |

Seven rejected cases cover an out-of-range literal, an incompatible typed
operand, a missing path return, bare and void-call returns, an explicit result
that conflicts with the initializer, and an optional call used as a value.

## Reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and Valgrind
3.18.1. Kenbi 0.2.0 was built in release mode from commit
`3c168d25d2c67392883c91e215f1eb905cb1f3fe`. The executable SHA-256 was
`608d6f2a77000086216a6b1e5255fbe50f654fc971d02aae07f6e9b472d36ce0`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendInvokedArrowResultContext' -count=1 -v -timeout=25m
```

The test skips LSan when its runtime reports ptrace interference. For the
separate LSan run, the Kenbi-checked CLI output was compiled with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and executed
with `LSAN_OPTIONS=exitcode=23`.
