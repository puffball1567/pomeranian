# Block arrow return inference verification

The fixture covers nested branches, loop exits, switch fallthrough, destructured
parameters, inferred void bodies, generic and default arguments, and a collection
callback. An owning record is returned from both branches of one arrow.
[Pomeranian fixture](../../internal/cppfrontendtest/testdata/block_arrow_results.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/block_arrow_results_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All eight stdout lines (100 bytes) matched, with empty stderr. The void arrow's nested value-returning arrow did not affect its outer result. |
| Explicit type equivalence | A separate example produced byte-identical KIR and C++ when explicit return types were added to a block with a default argument and a block with a bare return. |
| Kenbi | File-wide ownership, bounds and initialization passed on 234 frontend translation units and 766 reported function-name entries. The generated C++ reported 91 entries, six verified modeled memory functions, zero Red and zero unsafe vouches. |
| Runtime memory | Clang and GCC UBSan passed at `-O2`, and ASan/UBSan passed at `-O0` and `-O2`. Both Valgrind profiles reported seven allocations, seven frees, zero live bytes and zero errors. Standalone LSan passed outside the ptrace-restricted sandbox. |
| Frontend memory | Valgrind reported zero live bytes and zero errors for both accepted inference and rejected mixed return types. The runs had 33,958 and 536 allocations and frees respectively. The accepted run emitted identical KIR. |
| CLI and regression | `pomec emit`, `check`, `build` and `run` passed, along with the targeted arrow, defaults, callback and statement-terminator tests. |

Nine rejection cases check conflicting return types (including integer
widths in both branch orders), bare and valued returns in the same block,
missing returns on conditional, loop and switch paths, and a void call used
as a return value inside a block.

## Reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and Valgrind
3.18.1. Kenbi 0.2.0 was built in release mode from commit
`3c168d25d2c67392883c91e215f1eb905cb1f3fe`, excluding local checkout edits. The
executable SHA-256 was
`8b2f4d8e908ed7c166e41e36c96e9e91aebbac3ca3c2f64fee3be1caf0176116`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendBlockArrowResultInference' -count=1 -v -timeout=25m
```

The test skips LSan when its runtime reports ptrace interference. The
standalone run compiled the Kenbi-checked C++ with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and ran it
with `LSAN_OPTIONS=exitcode=23`.
