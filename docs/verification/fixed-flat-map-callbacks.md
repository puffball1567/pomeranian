# Resolved fixed-input flatMap callbacks

A proven non-null callback can append directly to an owning `flatMap` result
on a copyable fixed input. The path accepts named functions, resolved
overloads, specialized generic references and borrowed methods. An owning
callback result can supply the output type. Fixed chunks with a typed owning
destination allow the compiler to reserve the product of the input and chunk
extents before traversal. Empty inputs and empty chunks reserve no storage.

[Pomeranian fixture](../../internal/cppfrontendtest/testdata/fixed_flat_map_callbacks.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/fixed_flat_map_callbacks_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All 10 stdout lines (121 bytes) matched with empty program stderr. The fixture covers input and callback selection order, indexed calls, generic and overloaded results, saved function values, owning string chunks, mutation through a borrowed method, empty inputs and chunks, and a 4,098-element result. |
| KIR | The fixture uses eight direct `array-flatMap` operations and one `borrowed-array-flatMap`. The fixed result without an owning annotation and the indirect callback without a structural proof use `array-flat`. Three static controls cover mismatched elements, the wrong index type and a nullable fixed-result callback. |
| Kenbi | File-wide ownership, bounds and initialization passed across 235 frontend translation units and 784 reported function-name entries. Generated C++ reported 88 entries. All eight modeled memory functions were verified, with zero Red findings and zero unsafe vouches. |
| Frontend memory | Full Valgrind found zero live bytes and zero errors on acceptance and rejection. The accepted source made 27,918 allocations and frees and emitted the same KIR with and without instrumentation. The mismatched-element input made 748 allocations and frees and emitted no KIR. |
| Runtime memory | Clang and GCC UBSan passed at `-O2`. Clang ASan/UBSan passed at `-O0` and `-O2`. Full Valgrind found zero live bytes and zero errors, with 18 allocations and frees at `-O0` and 17 at `-O2`. Standalone LSan passed outside the ptrace-restricted sandbox. |
| CLI | `pomec emit`, `check`, `build`, `run` and `fmt` passed. Formatting preserved KIR byte for byte. |
| Related regressions | Twenty-three targeted KIR tests passed. The previous fixed-input, conditional, join, block and arrow fixtures each passed a Kenbi-gated CLI run and matched their handwritten C++ output. The source compiler, CLI and coverage catalog package checks passed. |

The package-wide repeat of the frontend Kenbi gate hit its ten-minute
deadline before starting the broader frontend regression batch. The
pre-build frontend gate and the individual native checks above completed.

## Exact reservation

The `-O2` allocation comparison used the same generated C++ twice. A second
copy omitted the single `kir_flatmap_result.reserve(4098);` statement. Both
copies passed Kenbi and matched the reference output. With the reservation,
the fixture used 17 allocations and 110,089 cumulative allocated bytes.
Without that reservation, it used 29 allocations and 208,361 cumulative
allocated bytes. These are whole-fixture Valgrind counts.

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and
Valgrind 3.18.1. Kenbi 0.2.0 was built in release mode from
`110d873229dbe5cd7f30c88b0525ccfe9c008fcb`, the same revision as the
[current baseline](flat-map-select-context.md). The checker executable
SHA-256 was `ca968ff92a8517c1b4b5302b23067cb46747297b76785f7be9994842e23fa986`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(FixedFlatMap.*|Kenbi)$' -count=1 -v -timeout=30m
go test -buildvcs=false ./kir -run '^TestDynamicFlatMap' -count=1
```

The frontend test skips LSan when it detects ptrace interference. The
standalone check used the Kenbi-checked CLI output with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and
`LSAN_OPTIONS=exitcode=23`.
