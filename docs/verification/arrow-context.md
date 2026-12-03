# Contextual arrow parameter verification

The fixture uses bare and parenthesized parameters, a mixed annotated list, a
destructured parameter, a typed immutable capture, callbacks in default and
return positions, and a generic call with earlier argument evidence. Fixed and
dynamic arrays supply element, index, comparator and accumulator types.
[Pomeranian fixture](../../internal/cppfrontendtest/testdata/arrow_context.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/arrow_context_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All six stdout lines (64 bytes) matched, with empty stderr. The comparison covers `uint8` wrapping and contextual literal returns, indexed map, captured map/filter, reduction, sorting and output from a void callback. |
| Explicit type equivalence | A separate typed-callback and array-reduction example emitted byte-identical KIR and C++ with or without parameter annotations. Formatting preserved its KIR. |
| Kenbi | File-wide ownership, bounds and initialization passed on 235 frontend translation units and 770 reported function-name entries. The generated C++ reported 96 entries, six verified modeled memory functions, zero Red and zero unsafe vouches. |
| Runtime memory | Clang and GCC UBSan passed at `-O2`, and ASan/UBSan passed at `-O0` and `-O2`. Both Valgrind profiles reported nine allocations, nine frees, zero live bytes and zero errors. Standalone LSan passed outside the ptrace-restricted sandbox. |
| Frontend memory | Valgrind reported zero live bytes and zero errors for accepted inference and a rejected missing context. The runs had 29,264 and 374 allocations and frees respectively. The accepted run emitted identical KIR. |
| CLI and regression | `pomec emit`, `check`, `build`, `run` and `fmt` passed, along with the targeted arrow, defaults, callback and terminator tests. |

Eight rejection cases cover missing or ambiguous context, wrong parameter
counts, mismatched parameter or return types, defaults requiring explicit
parameter types and unsupported mutable captures. Callback operands have
concrete checked types in KIR.

## Reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and Valgrind
3.18.1. Kenbi 0.2.0 was built in release mode from commit
`3c168d25d2c67392883c91e215f1eb905cb1f3fe`, excluding local checkout edits. The
executable SHA-256 was
`3c94d6b74094e5e98f8fa51f0dc0e808baeba596f3770737cab22461ad7bac85`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendArrowParameterContext' -count=1 -v -timeout=25m
```

The test skips LSan when its runtime reports ptrace interference. The
standalone run compiled the Kenbi-checked C++ with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and ran it
with `LSAN_OPTIONS=exitcode=23`.
