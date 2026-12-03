# Contextual flatMap literal storage

An inferred `flatMap` callback with an `Array<T>` destination can return a
plain literal as an owning chunk when a fixed outer array would exceed the
fixed storage or rank limit. The hint applies to expression bodies and
conditional or block returns. Each element retains the destination type
`T`, and a fitting literal retains its fixed shape.

[Pomeranian fixture](../../internal/cppfrontendtest/testdata/flat_map_literal_budget.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/flat_map_literal_budget_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All eight stdout lines (55 bytes) matched with empty program stderr. The fixture covers plain and conditional large rows, empty Box callback returns, fixed input, rank-eight array elements and small fixed chunks. |
| KIR | Four callbacks return `Array<[2049]uint8>` for literal and conditional chunks. A callback returning rank-eight elements uses an owning outer chunk. The small callback retains `[2][2]uint8`. An inferred large literal generated the same KIR as an explicit `Array<Row>` callback. |
| Static rejections | Four controls reject an oversized untyped callback, an oversized ordinary literal, an oversized explicit fixed result and a mismatched element in an owning chunk. They emit no KIR. |
| Kenbi | File-wide ownership, bounds and initialization passed for 235 frontend translation units and 786 reported function-name entries. Generated C++ reported 84 entries, zero Red and zero unsafe vouches. Six of seven modeled memory functions were verified. The remaining flow lists `push_back` at the trusted frontier. |
| Runtime memory | Clang and GCC UBSan passed at `-O2`. Clang ASan/UBSan and full Valgrind passed at `-O0` and `-O2`. Each Valgrind run counted 21 allocations and frees, zero live bytes and zero errors. Standalone LSan passed outside the ptrace-restricted sandbox. |
| Frontend memory | Full Valgrind found zero live bytes and zero errors on both paths. The accepted source made 36,101 allocations and frees and emitted identical KIR under instrumentation. An oversized untyped literal was rejected with 1,450 allocations and frees. |
| CLI and regressions | `pomec emit`, `check`, `build`, `run` and `fmt` passed. Formatting preserved KIR byte for byte. Twenty-seven targeted frontend tests and 11 targeted KIR tests passed. The source compiler, CLI and coverage catalog package checks also passed. |
| Public compiler matrix | Quickstart, modules and native strings passed `check` and returned matching C++ and KIR file and stdout emissions. The checked library client built with both generated headers and matched the handwritten result. Ten paths rejected Red. C++ emit, KIR emit, `check`, `build`, `run` and `test` each rejected missing reports and unsafe vouches while preserving existing output. |

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang and libclang 14.0.0, GCC
11.4.0 and Valgrind 3.18.1. Kenbi 0.3.0 was built in release mode from
revision `f1687be7492c9be62191093245ccabf9dc0aa23f`. Its executable SHA-256
was `58b35cbf218d01649d56e5de8cd775f6cdde005f2adfde9ef391b7f55961f255`.
The revision extends recognition of lambda closure classes to the names
reported by newer libclang versions. The report schema, annotation interface
and target profiles match the [previous baseline](flat-map-chunk-storage.md).
The verified host matrix uses libclang 14.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(FlatMapLiteralBudget.*|Kenbi)$' -count=1 -v -timeout=30m
python3 scripts/verify-compiler-commands.py --driver <path-to-pomec> \
  --bindings <path-to-pomeranian-bindings> --kenbi <path-to-kenbi> \
  --report <path-to-report.json>
```

The additional report controls forwarded the failing static positive controls.
On successful Kenbi calls they omitted the report or added one unsafe vouch.

The frontend test skips LSan when the runtime reports ptrace interference.
The standalone check used the Kenbi-checked CLI output compiled with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and ran
it with `LSAN_OPTIONS=exitcode=23`.
