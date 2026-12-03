# Contextual flatMap spread chunks

An inferred callback with an `Array<T>` destination can use `T` to check
literal segments of a spread or `concat`. The hint is available before
the first typed operand. For owning and Box inputs, fixed segments keep a
fixed chunk when their combined shape fits. An oversized all-fixed
concatenation becomes an owning chunk under the typed destination.

[Pomeranian fixture](../../internal/cppfrontendtest/testdata/flat_map_spread_context.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/flat_map_spread_context_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All eight stdout lines (80 bytes) matched with empty program stderr. The fixture covers evaluation order, a narrow literal before a fixed spread, nested spread literals inside `concat`, fixed and owning returns, and borrowed Box payloads. |
| KIR | The conditional and Box callbacks each retain a `[3]uint8` chunk. The mixed block and 4,098-element concatenation use `Array<uint8>`. Two fixed rows of 2,049 elements each join as `Array<[2049]uint8>`. |
| Static rejections | The frontend rejects an out-of-range `uint8` literal, incompatible element widths, an oversized untyped callback chunk, and an oversized ordinary fixed `concat`. These controls emit no KIR. |
| Kenbi | File-wide ownership, bounds and initialization passed for 235 frontend translation units and 785 reported function-name entries. Generated C++ reported 83 entries, zero Red and zero unsafe vouches. Six of seven modeled memory functions were verified. The remaining flow lists `push_back` at the trusted frontier. |
| Runtime memory | Clang and GCC UBSan passed at `-O2`. Clang ASan/UBSan and full Valgrind passed at `-O0` and `-O2`. Both Valgrind runs counted 23 allocations and 23 frees, with zero live bytes and zero errors. Standalone LSan passed outside the ptrace-restricted sandbox. |
| Frontend memory | Full Valgrind reported zero live bytes and zero errors for acceptance and the out-of-range rejection. The accepted source made 28,797 allocations and frees and emitted the same KIR under instrumentation. The rejected source made 1,086 allocations and frees. |
| CLI and regressions | `pomec emit`, `check`, `build`, `run` and `fmt` passed. Formatting preserved KIR byte for byte. Twenty-three targeted frontend tests and 11 targeted KIR tests passed. Source compiler, CLI and coverage catalog package checks also passed. |

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and
Valgrind 3.18.1. Kenbi 0.3.0 was built from the release archive at
`eb727e4411b971001560fbf10b70ade08c698f76`, the
[verified baseline](flat-map-chunk-storage.md#checker-and-reproduction).
The executable SHA-256 was
`d199f4586fd4c3746abae07281e8c929420c0fdc77515aa685ac6d112114bf1c`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(FlatMapSpreadContext.*|Kenbi)$' -count=1 -v -timeout=30m
```

The frontend test skips LSan when the runtime reports ptrace interference.
The standalone check used the Kenbi-checked CLI output compiled with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and ran
it with `LSAN_OPTIONS=exitcode=23`.
