# Contextual flatMap mixed return verification

An inferred `flatMap` block on an owning input can combine fixed and owning
array chunks when the destination is `Array<T>` and the checked return
elements have type `T`. The block is type-checked once. If the checked chunks
require an owning result, each fixed return is converted on its own path using
existing array operations. Equal fixed shapes retain their original type.
[Pomeranian fixture](../../internal/cppfrontendtest/testdata/flat_map_join_context.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/flat_map_join_context_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All six stdout lines (89 bytes) matched, with empty program stderr. The fixture covers existing fixed and owning arrays, empty literals, typed spreads, captured strings and borrowed Box payloads. The selected function call ran once. |
| Explicit type equivalence | An inferred equal-length chunk emitted the same KIR as an explicit `[1]uint8` chunk. Inferred conversion of a fixed value to an owning chunk emitted the same KIR as `return [...saved]` under an explicit `Array<uint8>` result. |
| Kenbi | File-wide ownership, bounds and initialization passed for 235 frontend translation units and 781 reported function-name entries. The generated C++ reported 83 entries, zero Red and zero unsafe vouches. Kenbi fully verified six of seven modeled memory functions. The remaining flow lists `push_back` at the trusted frontier. |
| Runtime memory | Clang and GCC UBSan passed at `-O2`, and Clang ASan/UBSan passed at `-O0` and `-O2`. Full Valgrind recorded 50 allocations, 50 frees, zero live bytes and zero errors at each optimization level. Standalone LSan passed outside the ptrace-restricted sandbox. |
| Frontend memory | Full Valgrind found zero live bytes and zero errors on success and rejection. The accepted source made 26,358 allocations and frees and emitted identical KIR with and without instrumentation. The incompatible-element rejection made 1,218 allocations and frees and emitted no KIR. |
| CLI and regressions | `pomec emit`, `check`, `build`, `run` and `fmt` passed. Formatting preserved the fixture's KIR. Nineteen targeted frontend tests passed, including prior flatMap context, flattening capacity, callback effects and Box map rejection tests. |

Five rejected cases cover different element types, an untyped destination,
an incompatible explicit callback type, a missing return path and a scalar
return in an array callback.

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and Valgrind
3.18.1. Kenbi 0.2.0 was built in release mode from the verified commit
`f77c660e2e0e0be89fca13f7755beb0e1257d2c3`. Its executable SHA-256 was
`933389060b908cef00831446d07a5842f2a311b4d827c322360b425d2350083c`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendFlatMapJoinContext' -count=1 -v -timeout=30m
```

The test skips LSan when the runtime reports ptrace interference. The separate
LSan run compiled the Kenbi-checked CLI output with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and ran it
with `LSAN_OPTIONS=exitcode=23`.
