# Nested flatMap concatenation

Inferred callbacks with an `Array<T>` destination use `T` to check nested
spread operands, `concat` arguments and builtin `.concat(...)` receivers.
Conditional operands retain a common fixed shape when possible and join
compatible fixed and owning alternatives as an owning value. Declared
extension methods continue to resolve using ordinary receiver typing.

[Pomeranian fixture](../../internal/cppfrontendtest/testdata/flat_map_nested_concat.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/flat_map_nested_concat_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All eight stdout lines (99 bytes) matched with empty program stderr. The trace records a single evaluation of each condition and a call to the selected branch only. It covers a spread of a nested `concat`, chained array-literal methods on Box payloads, a fixed input and 4,099 output elements. |
| KIR | The fixed nested-spread and Box callbacks retain `[5]uint8` chunks. The mixed conditional, fixed-input spread and oversized nested chunk use `Array<uint8>`. A declared `concat` extension retains a `[1]int64` receiver while returning `[1]uint8`. |
| Static rejections | Five controls reject an out-of-range narrow literal, mixed element widths, a non-boolean condition, missing destination type context and the same array-literal receiver outside a contextual callback. |
| Kenbi | File-wide ownership, bounds and initialization passed for 235 frontend translation units and 786 reported function-name entries. Generated C++ reported 83 entries, zero Red and zero unsafe vouches. Six of seven modeled memory functions were verified. The remaining flow lists `push_back` at the trusted frontier. |
| Runtime memory | Clang and GCC UBSan passed at `-O2`. Clang ASan/UBSan and full Valgrind passed at `-O0` and `-O2`. Each Valgrind run recorded 38 allocations, 38 frees, zero live bytes and zero errors. Standalone LSan passed outside the ptrace-restricted sandbox. |
| Frontend memory | Full Valgrind reported zero live bytes and zero errors for acceptance and the out-of-range rejection. The accepted source made 27,978 allocations and frees and produced identical KIR under instrumentation. The rejected source made 1,155 allocations and frees and emitted no KIR. |
| CLI | `pomec emit`, `check`, `build`, `run` and `fmt` passed. Formatting preserved KIR byte for byte. |
| Regressions | Twenty-four targeted frontend tests and 11 targeted KIR tests passed. The source compiler, CLI and coverage catalog package checks also passed. |

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and
Valgrind 3.18.1. Kenbi 0.3.0 was built in release mode from the archive at
`eb727e4411b971001560fbf10b70ade08c698f76`, the
[verified baseline](flat-map-chunk-storage.md#checker-and-reproduction).
The executable SHA-256 was
`bade5cd73a4c93b78df8c9b5e1cd99045ae2ec81733cd9a087783f23dfb854ed`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(FlatMapNestedConcat.*|Kenbi)$' -count=1 -v -timeout=30m
```

The frontend test skips LSan when the runtime reports ptrace interference.
The standalone check used the Kenbi-checked CLI output compiled with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and ran
it with `LSAN_OPTIONS=exitcode=23`.
