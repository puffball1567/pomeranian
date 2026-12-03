# Contextual flatMap chunk verification

A typed `flatMap` destination supplies a fixed chunk type or the elements of
an inferred literal chunk. The fixture covers fixed and owning receivers,
zero-length inputs and chunks, variable-length conditional chunks, existing
typed chunks, captured values and borrowed Box payloads. A typed fixed and
owning example each checks whether inference preserves the generated artifacts
of the corresponding explicit annotation.
[Pomeranian fixture](../../internal/cppfrontendtest/testdata/flat_map_arrow_context.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/flat_map_arrow_context_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All seven stdout lines (110 bytes) matched, with empty program stderr. The output checks chunk order, skips the callback for an empty input, and verifies that Box payloads survive traversal. |
| Explicit type equivalence | Both fixed and owning examples emitted byte-identical KIR and C++ with inferred or explicit chunk annotations. Formatting preserved their KIR. |
| Kenbi | File-wide ownership, bounds and initialization passed for 235 frontend translation units and 778 reported function-name entries. The generated C++ reported 88 entries, zero Red and zero unsafe vouches. Kenbi fully verified six of seven modeled memory functions. The remaining flow lists `push_back` at the trusted frontier. |
| Runtime memory | Clang and GCC UBSan passed at `-O2`, and Clang ASan/UBSan passed at `-O0` and `-O2`. Full Valgrind recorded 41 allocations, 41 frees, zero live bytes and zero errors in each profile. Standalone LSan passed outside the ptrace-restricted sandbox. |
| Frontend memory | Full Valgrind found zero live bytes and zero errors on success and rejection. The accepted source made 29,265 allocations and frees and emitted identical KIR with and without instrumentation. The rejected range case made 507 allocations and frees and emitted no KIR. |
| CLI and regressions | `pomec emit`, `check`, `build`, `run` and `fmt` passed. Thirteen targeted frontend tests passed, including earlier arrow result inference, fixed flattening, callback effects and ownership-aware rejection. |
| Public compiler matrix | Quickstart, module and native import checks passed with matching C++ and KIR output. The C++ and C ABI library headers supported the checked client. Ten command paths rejected Red. Each of C++ emit, KIR emit, `check`, `build`, `run` and `test` rejected missing reports and unsafe vouches while preserving existing outputs. |

Six rejected cases cover a wrong fixed chunk length, a non-divisible fixed
output length, a conflicting explicit result, an out-of-range literal, a
non-array return and incompatible inferred block return shapes.

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and Valgrind
3.18.1. Kenbi 0.2.0 was built in release mode from commit
`f77c660e2e0e0be89fca13f7755beb0e1257d2c3`. Its executable SHA-256 was
`7ed91956b3b625d20d2724ebab6c207085c3689271a407f853d50473240f6233`.

This revision adds configured-check examples for the MCP `explain_finding`
tool. The native checker sources and report interface are identical to the
previous verified revision. The upstream example verifier passed all 30 states
of its ten configured-check examples.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendFlatMapArrowContext' -count=1 -v -timeout=30m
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
