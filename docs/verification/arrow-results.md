# Local arrow return inference verification

This record covers the initial expression-body implementation. Later support
for blocks and destructured parameters has its own verification record.
[Block arrow verification](block-arrow-results.md).

The fixture covers integer, floating-point, boolean, owning record, callable
and `void` results. It exercises immediate calls, a typed captured binding, an
array callback, numeric generics, rest arguments and inferred arrows both with
and inside default arguments. [Pomeranian fixture](../../internal/cppfrontendtest/testdata/arrow_results.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/arrow_results_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All eight stdout lines (92 bytes) matched, with empty stderr. The boolean and void callbacks printed once each. |
| Explicit type equivalence | A separate example with inferred numeric and void results, including a default argument, produced byte-identical KIR and C++ after adding explicit return types. |
| Kenbi | The compiler passed file-wide ownership, bounds and initialization checks on 234 translation units and 765 reported function-name entries. The generated C++ reported 108 names, six verified modeled memory functions, zero Red and zero unsafe vouches. |
| Runtime memory | Clang and GCC UBSan passed at `-O2`, and ASan/UBSan passed at `-O0` and `-O2`. Both Valgrind profiles reported eight allocations, eight frees, zero live bytes and zero errors. Standalone LSan passed outside the ptrace-restricted sandbox. |
| Frontend memory | Valgrind reported zero live bytes and errors for valid inference and a rejected mutable capture. Those runs had 28,030 and 564 allocations and frees respectively. The accepted run emitted identical KIR. |
| CLI and regression | `pomec emit`, `check`, `build` and `run` passed. The targeted frontend batch passed, including explicit arrow forms, defaults, rest syntax, callback transport and lexical capture regressions. |

Rejections cover omitted results on blocks and destructured parameters,
mutable and not-yet-initialized captures, mismatched callable annotations and
ill-typed operands. The compiler resolves return types and checks expression
bodies in their lexical environment before KIR validation.

## Reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and Valgrind
3.18.1. Kenbi 0.2.0 was built in release mode from commit
`3c168d25d2c67392883c91e215f1eb905cb1f3fe`, excluding local checkout edits. The
executable SHA-256 was
`663d724837716174937e85fa9ef01d0462517b4f2e69ab53b1e62206139eae05`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendArrowResultInference' -count=1 -v -timeout=25m
```

The test skips LSan when the runtime reports ptrace interference. The
standalone run compiled the Kenbi-checked C++ with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and ran it
with `LSAN_OPTIONS=exitcode=23`.
