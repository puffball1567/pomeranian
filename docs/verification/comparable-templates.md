# C++ comparable templates

The C++ emitter applies the same recursive value predicate to
`comparable` template parameters and structural record equality.
Boolean, fixed-width integer, floating-point, supported complex, string
and scoped enum values are comparable. Fixed arrays and records
recursively check their element or field types, including arrays of
length zero. This predicate excludes callables, dynamic arrays and maps
even when their native C++ types provide equality.

[Pomeranian fixture](../../internal/cppfrontendtest/testdata/comparable_templates.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/comparable_templates_reference.cpp).

| Check | Result |
| --- | --- |
| Template participation | The emitted template accepts fixed-width integers, strings, a scoped enum and nested fixed arrays. Compile-time probes reject unscoped enums, callbacks, zero-length arrays of callbacks, vectors, maps, long double and an unrelated equality-enabled struct. |
| Regression control | Replacing the Pomeranian concept with `std::equality_comparable` caused the seven negative assertions to fail. Kenbi stopped the control during static analysis. |
| Native behavior | Both lines of output (80 bytes) matched the handwritten C++ reference. The fixture covers direct generic calls, forwarding through a generic record, empty and nested arrays, independent string copies and component-wise complex equality. |
| Memory | Clang and GCC UBSan passed at `-O2`. Clang ASan/UBSan passed at `-O0` and `-O2`. Valgrind reported zero errors and zero live bytes at both optimization levels. Standalone LSan passed without ptrace and matched the reference output. |
| Kenbi | The frontend gate checked 235 translation units and 804 reported function-name entries for ownership, bounds and initialization. The CLI-generated C++ had 95 entries, six of six modeled memory functions verified, zero Red and zero unsafe vouches. |
| Public CLI | Quickstart, modules and native strings passed `check` and C++/KIR emission comparisons. The client for the C++ and C ABI headers matched handwritten C++. Ten public paths rejected Red. C++ emit, KIR emit, `check`, `build`, `run` and `test` each rejected both missing reports and unsafe vouches while preserving existing artifacts. |
| Regressions | All 32 selected KIR tests passed. Fourteen frontend regressions passed, including generic aggregate matrices, freestanding records and native enum imports. The new template test passed in a separate run after its probe was updated to use module emission, which preserves the symbols read from KIR. |

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang and libclang 14.0.0,
GCC 11.4.0 and Valgrind 3.18.1. The Kenbi 0.3.0 release build came from
`0150f6db96fb55548d6c0f9895bfe677c8e9cd5c`. Its SHA-256 was
`65eaa5853d43eab8059ec97c98fab418b74d3a2c502382862dd20b240fc3a08c`.
The libclang SHA-256 was
`7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5`.

The update uses file locations for macro expansions, searches for builtin
headers beside the loaded library path and its resolved target, and
recognizes memory-active closures passed through a converted argument.
The upstream lambda fixture reported its three expected static findings
including `UNSUPPORTED_CONSTRUCT` at the converted closure handoff.

```sh
export KIR_KENBI="<path-to-kenbi>"
export KENBI_LIBCLANG="<path-to-libclang>"
go test -buildvcs=false ./kir \
  -run '^Test(PortableComparableConstraintGenerics|CPPStructuralRecordFamilies|CallbackStorage|NativeEnum)' \
  -count=1 -v
go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(ComparableTemplates|RecordEquality|GenericRecords|Kenbi)$' \
  -skip '/CompilerMemory$' -count=1 -v -timeout=25m
python3 scripts/verify-compiler-commands.py --driver "<path-to-pomec>" \
  --bindings "<path-to-pomeranian-bindings>" --kenbi "$KIR_KENBI" \
  --report "<path-to-report.json>"
```

The missing-report and unsafe-vouch controls forwarded the real checker's
failed static positive controls. A successful checker call produced an
empty report stream or an unsafe vouch in the corresponding control.
The package LSan subtests skipped under ptrace. The standalone LSan check
used Kenbi-checked `pomec emit -executable`
output with `clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak`
and ran with `LSAN_OPTIONS=exitcode=23` without ptrace.
