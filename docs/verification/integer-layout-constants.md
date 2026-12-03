# Alignment and conversion in constant expressions

Module constants and fixed array bounds can use `tryBitCeil`,
`tryAlignUp`, `tryAlignDown`, `isAligned`, `tryInteger<To>` and
`saturatingInteger<To>`. Checked conversion accepts the existing
fixed-width integer and IEEE binary32/binary64 input types. Saturating
conversion operates on fixed-width integer inputs.

```ts
type Buffer = [tryAlignUp(uint16(41), uint16(16)).value]uint8
type Table = [tryInteger<uint8>(7.75).value]int64
```

Alignment checks the power-of-two precondition and the destination width
before rounding up. Checked floating conversion truncates toward zero and
uses exact power-of-two range bounds, including the upper bounds of
`int64` and `uint64`. It returns the usual failure record for NaN, infinity
and out-of-range results.

| Check | Result |
| --- | --- |
| Handwritten C++ differential | All 448 rows (6,311 bytes) matched, covering 44 alignment and ceiling cases across the four unsigned widths, 244 checked/saturating conversion cases across all 64 integer type pairs, and 160 checked floating conversion cases. Floating inputs include NaN, infinities, signed zero, fractions and values around every destination's boundaries. |
| KIR and freestanding | The three matrices contain no runtime opcode for the folded operations. The composition fixture uses a forward dependency, checked conversion of a floating constant, alignment-derived array lengths and a constant table. `pomec emit`, `check`, `build` and `run` passed, the executable returned 42, and the freestanding object had zero undefined symbols. |
| Rejections | The frontend rejected mismatched signedness or widths, malformed arity, invalid source or target types, cycles, oversized lengths and runtime calls in dormant branches. |
| Generated memory | Clang ASan/UBSan, GCC UBSan and Valgrind returned matching transcripts with empty program stderr. Standalone LSan matched all three handwritten reference transcripts and the composition fixture. |
| Compiler memory | ASan/UBSan, LSan and full Valgrind produced identical KIR or diagnostics for an accepted input and a normally rejected input. Valgrind reported zero errors and zero live bytes in both runs. |
| Kenbi | The frontend passed file-wide ownership, bounds and initialization checks for 238 translation units and 814 reported function-name entries. Each generated matrix had 71 entries, six of six modeled memory functions verified, zero Red and zero unsafe vouches. |
| Public commands and regressions | The public command matrix passed for quickstart, modules and native strings, including ten Red rejections and matching C++ and C ABI client output. All 17 selected frontend tests and 30 selected KIR tests passed, including runtime alignment and conversion, native enum flags and freestanding tests. |

[Shape composition fixture](../../internal/cppfrontendtest/testdata/integer_layout_constants.kirsrc)
and [handwritten matrix reference](../../internal/cppfrontendtest/testdata/integer_layout_constants_reference.cpp).

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang and libclang 14.0.0,
GCC 11.4.0 and Valgrind 3.18.1. The Kenbi 0.3.0 release binary came from
the committed `0150f6db96fb55548d6c0f9895bfe677c8e9cd5c` checkout.
Its SHA-256 was
`d715f77e8646135af3e66b0fba36610de907ac15a0f74fe1c027573722e6b31d`.
The libclang SHA-256 was
`7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5`.
The sibling working tree later had local edits to the compile-line
information supplied to effect collection. Verification used the
committed archive.

```sh
export KIR_KENBI="<path-to-kenbi>"
export KENBI_LIBCLANG="<path-to-libclang>"
go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(Kenbi|IntegerLayoutConstant(s|Extent|Rejections)|IntegerAlignment|IntegerConversion)$' \
  -skip '/CompilerMemory$' -count=1 -v -timeout=25m
go test -buildvcs=false ./kir \
  -run '^Test(Integer(Alignment|Conversion)|FloatingInteger|NativeEnum)' -count=1 -v
```

The package LSan subtests skipped when ptrace interfered with their runtime
control. Standalone LSan used Kenbi-checked `pomec emit -executable` output
compiled with `-fsanitize=leak -fno-pie -no-pie` and ran with
`LSAN_OPTIONS=exitcode=23` without ptrace. The ASan/UBSan frontend ran
the accepted and rejected compiler inputs with leak checking enabled in the
same environment.
