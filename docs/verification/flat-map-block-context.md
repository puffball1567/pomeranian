# Contextual flatMap block returns verification

An inline `flatMap` block with a typed owning destination can return array
literals of different lengths. Lengths are collected from returns in nested
statements and switch cases before the body is checked. Equal-length literal
returns use a fixed chunk, including a zero-length chunk. Differing lengths
use an owning chunk. The fixture covers callback order, an empty input, a
switch, and captured strings on borrowed Box inputs.
[Pomeranian fixture](../../internal/cppfrontendtest/testdata/flat_map_block_context.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/flat_map_block_context_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All six stdout lines (90 bytes) matched, with empty program stderr. The output confirms which callbacks run, chunk order, the empty-input result and the preserved Box payloads. |
| Explicit type equivalence | Inferred fixed, empty and variable-length block chunks emitted byte-identical KIR to their respective explicit `[2]uint8`, `[0]uint8` and `Array<uint8>` annotations. |
| Kenbi | File-wide ownership, bounds and initialization passed for 235 frontend translation units and 780 reported function-name entries. The generated C++ reported 84 entries, zero Red and zero unsafe vouches. Kenbi fully verified six of seven modeled memory functions. The remaining flow lists `push_back` at the trusted frontier. |
| Runtime memory | Clang and GCC UBSan passed at `-O2`, and Clang ASan/UBSan passed at `-O0` and `-O2`. Full Valgrind recorded 35 allocations, 35 frees, zero live bytes and zero errors at each optimization level. Standalone LSan passed outside the ptrace-restricted sandbox. |
| Frontend memory | Full Valgrind found zero live bytes and zero errors on success and rejection. The accepted source made 24,140 allocations and frees and emitted identical KIR with and without instrumentation. The range rejection made 989 allocations and frees and emitted no KIR. |
| CLI and regressions | `pomec emit`, `check`, `build`, `run` and `fmt` passed. Formatting preserved the fixture's KIR. Sixteen targeted frontend tests passed, including the previous `flatMap` and array result-inference cases, flattening capacity, callback effects and Box map rejections. |

Seven rejected cases cover a missing return path, an out-of-range literal,
bare and scalar returns, a restrictive explicit callback type, an incompatible
fixed destination and an untyped destination with an empty literal return.

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and Valgrind
3.18.1. Kenbi 0.2.0 was built in release mode from the verified commit
`f77c660e2e0e0be89fca13f7755beb0e1257d2c3`. Its executable SHA-256 was
`e9bee55ecb7fa9c70f8b6a96e383e4222ae8d5bc36b6646dba6acd6d2cd880fb`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendFlatMapBlockContext' -count=1 -v -timeout=30m
```

The test skips LSan when the runtime reports ptrace interference. The separate
LSan run compiled the Kenbi-checked CLI output with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and ran it
with `LSAN_OPTIONS=exitcode=23`.
