# Callback arrow result context verification

An arrow with explicitly typed parameters can omit its result annotation when
the surrounding callable signature supplies the result type. The fixture
covers typed locals and fixed arrays of callbacks, a return annotation, an
ordinary generic argument, a default argument, immutable capture aliases, a
record result and a `void` callback that evaluates a value-returning call.
[Pomeranian fixture](../../internal/cppfrontendtest/testdata/callback_result_context.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/callback_result_context_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All five stdout lines (122 bytes) matched, with empty program stderr. Output includes narrow integer results, captured and returned strings, empty arrays, a record and one callback effect. |
| Explicit type equivalence | A separate block-arrow example emitted byte-identical KIR and C++ with its return type inferred or explicit. Formatting preserved the inferred version's KIR. |
| Kenbi | File-wide ownership, bounds and initialization passed on 235 frontend translation units and 774 reported function-name entries. The generated C++ reported 91 entries, six verified modeled memory functions, zero Red and zero unsafe vouches. |
| Runtime memory | Clang and GCC UBSan passed at `-O2`, and Clang ASan/UBSan passed at `-O0` and `-O2`. Full Valgrind at both optimization levels reported 12 allocations, 12 frees, zero live bytes and zero errors for each run. Standalone LSan passed outside the ptrace-restricted sandbox. |
| Frontend memory | Full Valgrind found zero live bytes and zero errors on success and rejection. The accepted source made 24,188 allocations and frees and emitted identical KIR with and without instrumentation. The range rejection made 465 allocations and frees and emitted no KIR. |
| CLI and regressions | The new fixture passed `pomec emit`, `check`, `build`, `run` and `fmt`. Seventeen targeted frontend tests passed, including prior arrow behavior, shared ownership and native class signatures. |
| Public compiler matrix | Quickstart, module and native import checks passed with matching C++ and KIR output. The C++ and C ABI library headers supported the checked client. Ten command paths rejected Red. Each of C++ emit, KIR emit, `check`, `build`, `run` and `test` rejected missing reports and unsafe vouches while preserving existing outputs. |

Six rejection cases cover an out-of-range literal, mismatched parameter type
or count, a missing path return, an explicit result that conflicts with the
callback signature, and a non-call expression in a contextual `void` arrow.

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang 14.0.0, GCC 11.4.0, and Valgrind
3.18.1. Kenbi 0.2.0 was built in release mode from commit
`1d8dbac181bfd80f06a0f7567c7a049cf0aeba23`. Its executable SHA-256 was
`8735476b015ea8509889dc3ecfb9dc7168afc203c1773f42eb8fa8f16220dcc1`.

This Kenbi revision adds `@refcounted` declarations for the ownership axis.
The declaration identifies an explicit counter and its retain, release and
optional destroy functions. The upstream `tests/c/t329_refcount_clean.c`
fixture produced an empty findings array, zero Red and zero unsafe vouches.
Pomeranian's existing `std::shared_ptr` representation uses its standard
library control block. The new pass tracks explicitly annotated counter types.
The check command and JSON report fields used by Pomeranian retain their
existing interface.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendCallbackResultContext' -count=1 -v -timeout=30m
python3 scripts/verify-compiler-commands.py --driver <path-to-pomec> \
  --bindings <path-to-pomeranian-bindings> --kenbi <path-to-kenbi> \
  --report <path-to-report.json>
```

The additional report-rejection controls wrapped this Kenbi build and forwarded
its failing static positive controls unchanged. On a successful invocation,
the wrapper either omitted the JSON report or added one unsafe vouch to it.

The test skips LSan when the runtime reports ptrace interference. The separate
LSan run compiled the Kenbi-checked CLI output with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and ran it
with `LSAN_OPTIONS=exitcode=23`.
