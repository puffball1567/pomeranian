# Contextual flatMap conditional return verification

An inferred `flatMap` callback on an owning input can return a conditional
expression with fixed, owning and literal branches when the destination is
`Array<T>` and both branches have element type `T`. Equal fixed shapes
remain fixed. Nested conditional branches retain their individual result
contexts, and the selected branch performs any needed conversion.
[Pomeranian fixture](../../internal/cppfrontendtest/testdata/flat_map_select_context.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/flat_map_select_context_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All 11 stdout lines (135 bytes) matched, with empty program stderr. The transcript confirms that each condition runs once and only its selected function runs. Other cases cover nested conditions, empty literals, captured arrays over borrowed Box payloads and conditional returns inside a block. |
| Explicit type equivalence | The fixed conditional emitted byte-identical KIR to an explicit `[1]uint8` chunk. The mixed conditional emitted byte-identical KIR to an explicit `Array<uint8>` chunk with an owning spread on the fixed branch. |
| Kenbi | File-wide ownership, bounds and initialization passed for 235 frontend translation units and 782 reported function-name entries. Generated C++ reported 85 entries, zero Red and zero unsafe vouches. Kenbi fully verified six of seven modeled memory functions. The remaining flow lists `push_back` at the trusted frontier. |
| Runtime memory | Clang and GCC UBSan passed at `-O2`, and Clang ASan/UBSan passed at `-O0` and `-O2`. Full Valgrind recorded 58 allocations, 58 frees, zero live bytes and zero errors in each optimization profile. Standalone LSan passed outside the ptrace-restricted sandbox. |
| Frontend memory | Full Valgrind found zero live bytes and zero errors on both paths. The successful source made 26,704 allocations and frees and emitted identical KIR with and without instrumentation. The incompatible-branch rejection made 1,309 allocations and frees and emitted no KIR. |
| CLI and regressions | `pomec emit`, `check`, `build`, `run` and `fmt` passed. Formatting preserved the fixture's KIR. Twenty-two targeted frontend tests passed across conditional and block flatMap inference, earlier array callback behavior, flattening capacity and Box map rejections. |
| Public compiler matrix | Quickstart, module and native import checks passed with matching C++ and KIR output. The C++ and C ABI library headers supported the checked client. Ten command paths rejected Red. C++ emit, KIR emit, `check`, `build`, `run` and `test` each rejected missing reports and unsafe vouches while preserving existing outputs. |

Seven rejections cover a non-boolean condition, incompatible element types,
a missing typed destination, an explicit callback result, a scalar branch,
an out-of-range literal and a general conditional outside the callback context.

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and Valgrind
3.18.1. Kenbi 0.2.0 was built in release mode from commit
`110d873229dbe5cd7f30c88b0525ccfe9c008fcb`. Its executable SHA-256 was
`ee9225bf6ed31de89c41caa93d9071b3811dcd80af4ec96bb7c7c7ffd5bf2c57`.

The Kenbi revision adds a FreeRTOS evaluation of its execution-context check.
The native checker source and report interface match the previous verified
revision. The upstream `tests/run_tests_contexts.py --kenbi <path-to-kenbi>`
suite passed all 50 configured execution-context CLI checks.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendFlatMapSelectContext' -count=1 -v -timeout=30m
python3 scripts/verify-compiler-commands.py --driver <path-to-pomec> \
  --bindings <path-to-pomeranian-bindings> --kenbi <path-to-kenbi> \
  --report <path-to-report.json>
```

The additional report-rejection controls forwarded failing static positive
controls unchanged. On a successful checker invocation they either omitted
the JSON report or added one unsafe vouch.

The test skips LSan when the runtime reports ptrace interference. The separate
LSan run compiled the Kenbi-checked CLI output with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and ran it
with `LSAN_OPTIONS=exitcode=23`.
