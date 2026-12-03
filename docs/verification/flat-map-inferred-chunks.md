# Unannotated flatMap chunks

An inferred `flatMap` callback can join differently sized fixed chunks
or a mixture of fixed and owning chunks when their checked element types
agree. A return of `[]` can learn its element type from another checked
array return. The rule applies to nested conditionals, block returns
and `switch` cases. Fixed inputs with a common fixed chunk shape use a
fixed result.

[Pomeranian fixture](../../internal/cppfrontendtest/testdata/flat_map_inferred_chunks.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/flat_map_inferred_chunks_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All 11 stdout lines (159 bytes) matched with empty program stderr. The trace confirms one evaluation of each condition and only the selected callback branch running. Cases cover fixed and owning inputs, nested empties, Box payloads and string chunks returned from a switch. |
| KIR | Six inferred callbacks emit owning chunks with their observed element types. The equal-shape case on a fixed input emits a fixed `[2]int64` result. |
| Static rejections | Seven controls reject absent array evidence, an empty and scalar return, conflicting element widths in expressions and blocks, a non-boolean condition, fallthrough, and an empty conditional literal outside a contextual callback. They emit no KIR. |
| Kenbi | File-wide ownership, bounds and initialization passed for 235 frontend translation units and 787 reported function-name entries. Generated C++ reported 86 entries, zero Red and zero unsafe vouches. Six of seven modeled memory functions were verified. The remaining flow lists `push_back` at the trusted frontier. |
| Runtime memory | Clang and GCC UBSan passed at `-O2`. Clang ASan/UBSan and full Valgrind passed at `-O0` and `-O2`. Each Valgrind run counted 44 allocations, 44 frees, zero live bytes and zero errors. Standalone LSan passed outside the ptrace-restricted sandbox. |
| Frontend memory | Full Valgrind found zero live bytes and zero errors on both paths. The accepted source made 27,871 allocations and frees and emitted identical KIR under instrumentation. The all-empty rejection made 853 allocations and frees. |
| CLI and regressions | `pomec emit`, `check`, `build`, `run` and `fmt` passed. Formatting preserved KIR byte for byte. Twenty-nine targeted frontend tests and 11 targeted KIR tests passed. The source compiler, CLI and coverage catalog package checks passed. |
| Public compiler matrix | Quickstart, modules and native strings passed `check` and produced matching file and stdout emissions for C++ and KIR. Both generated library headers built with the checked client and matched the handwritten output. Ten paths rejected Red. C++ emit, KIR emit, `check`, `build`, `run` and `test` rejected missing reports and unsafe vouches while retaining existing output. |

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang and libclang 14.0.0, GCC
11.4.0 and Valgrind 3.18.1. Kenbi 0.3.0 was built in release mode from
`991392eb392c4309bd676da1496388ed29abbb10`. Its executable SHA-256 was
`3ea24c51dfefb3f407f449d73cc3479445c39c906b6ff78ea2c9448ec996aeff`.
The revision adds runtime libclang selection, building on the
[previous baseline](flat-map-literal-budget.md). The subsequent upstream
`e6b445f` commit changes only the CI workflow.

The Linux verification selected `/usr/lib/x86_64-linux-gnu/libclang-14.so.14.0.0`
through `KENBI_LIBCLANG`. The library SHA-256 was
`7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5`.
Automatic and explicit selection gave matching findings, coverage and
scope on the generated fixture. An invalid path reported a loader error
and blocked KIR emission while retaining the previous output.

```sh
export KENBI_LIBCLANG=<path-to-libclang>
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(FlatMapInferredChunks.*|Kenbi)$' -count=1 -v -timeout=30m
python3 scripts/verify-compiler-commands.py --driver <path-to-pomec> \
  --bindings <path-to-pomeranian-bindings> --kenbi <path-to-kenbi> \
  --report <path-to-report.json>
```

The report controls forwarded failing static positive controls unchanged.
On successful calls they omitted the report or added an unsafe vouch.
The frontend test skips LSan when it detects ptrace interference. For the
standalone run, the Kenbi-checked CLI output was compiled with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and run
with `LSAN_OPTIONS=exitcode=23`.
