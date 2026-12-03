# Map callback inference verification

The fixture exercises inferred `(value)` and `(value, key)` arrows, block
returns, a destructured record, immutable captures and a generic Map caller.
It also calls named predicates with inferred type arguments and with a partial
explicit prefix, including an imported alias. [Pomeranian fixture](../../internal/cppfrontendtest/testdata/map_callback_context.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/map_callback_context_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All five stdout lines (88 bytes) matched, with empty stderr. The effectful receiver produced one message. Updating a partition did not change the original string payload. |
| Explicit type equivalence | Adding parameter and return annotations to a filter arrow and explicit type arguments to a generic partition predicate produced byte-identical KIR and C++. |
| Kenbi | File-wide ownership, bounds and initialization passed for 235 frontend translation units and 773 reported function-name entries. The generated C++ reported 80 entries, six verified modeled memory functions, zero Red and zero unsafe vouches. |
| Runtime memory | Clang and GCC UBSan passed at `-O2`. ASan/UBSan passed at `-O0` and `-O2`. Both Valgrind profiles reported 53 allocations, 53 frees, zero live bytes and zero errors. Standalone LSan passed outside the ptrace-restricted sandbox. |
| Frontend memory | Valgrind reported zero live bytes and zero errors on successful inference and on a rejected generic type conflict. The runs had 31,534 and 989 allocations and frees respectively. The accepted run emitted identical KIR. |
| CLI and regression | `pomec emit`, `check`, `build` and `run` passed for the two-module fixture. Existing Map predicates, Map rejection cases and array callback inference also passed. |

The contextual checker uses the existing value, key and boolean types.
The generated program uses the same Map predicate operations, non-null proofs
and value snapshots as an explicitly typed predicate.
Eight rejection cases cover wrong receiver, arity, parameter or result types,
mutable captures, conflicting or missing type arguments and violated constraints.

## Reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and Valgrind
3.18.1. Kenbi 0.2.0 was built in release mode from commit
`3c168d25d2c67392883c91e215f1eb905cb1f3fe`, excluding local checkout edits. Its
executable SHA-256 was
`59c699aa3cfa129679c934723013fb842b553c43dbed0e022041120ee87152c7`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendMapCallbackContext' -count=1 -v -timeout=25m
```

The test skips LSan when its runtime reports ptrace interference. The
standalone run compiled the Kenbi-checked C++ with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and ran it
with `LSAN_OPTIONS=exitcode=23`.
