# Rounding and adjacent floating values in constant expressions

Module constants and pure fixed array lengths can evaluate `abs`, `floor`,
`ceil`, `trunc`, `round`, `copySign`, `nextAfter`, `nextUp` and `nextDown`
at either floating width. Rounding, sign changes and neighbor steps preserve
that width. A checked integer conversion can carry the result into an array
length, even when the target uses the integer-only freestanding profile.

```ts
const Width: uint8 = tryInteger<uint8>(ceil(nextUp(float32(3)))).value;
const Element: int64 = tryInteger<int64>(round(copySign(-20.5, 1.0))).value;
type Table = [tryInteger<uint8>(ceil(nextUp(float32(3)))).value]int64;
const Values: Table = repeat(Element, Width);
```

| Check | Result |
| --- | --- |
| Handwritten C++ differential | 268 rows and 2,412 results matched across both widths. The fixture covers signed zeros, subnormals, finite and infinite limits, quiet and signaling NaN inputs, and values around integral and halfway rounding boundaries. Neighbor steps in the C++ reference use integer bit representations. Non-NaN outputs match bit for bit, and NaN results match by classification. |
| KIR and native commands | The matrix and integer-only table contain no runtime floating math, neighbor, or classification opcodes. `pomec emit`, `check`, `build` and `run` passed. The table executable printed `42`, and the Clang freestanding object had zero undefined symbols. |
| Diagnostics | Seven malformed inputs were rejected for mixed widths, wrong arity, integer operands, a dependency cycle, shadowed builtins or an array length over the limit. |
| Generated memory | Clang ASan/UBSan, Clang and GCC UBSan, Valgrind and standalone LSan matched the reference. The matrix had zero Valgrind errors and zero bytes in use at exit. |
| Compiler memory | The ASan/UBSan frontend and Valgrind matched the output and exit status across 19 floating-math inputs. An accepted table and a rejected mixed-width input also matched with compiler leak checking enabled. Valgrind reported zero errors and zero bytes in use at exit for both of those cases. |
| Kenbi | File-wide ownership, bounds and initialization checks passed for 239 frontend translation units and 817 reported function-name entries. The generated matrix had 71 entries and all six modeled memory functions verified, with zero Red and zero unsafe vouches. |
| Selected regressions | All 18 selected frontend test groups and seven KIR test groups passed, including the existing runtime floating operations, ownership sequencing, and integer layout constants. |
| Public command regressions | The command matrix passed on quickstart, modules and native strings. C++ and C ABI clients both printed `42`. Ten command variants correctly rejected Red. |

[Shape fixture](../../internal/cppfrontendtest/testdata/floating_math_constants.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/floating_math_constants_reference.cpp).

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang and libclang 14.0.0,
GCC 11.4.0 and Valgrind 3.18.1. Kenbi 0.3.0 was built in release mode from
the committed `0150f6db96fb55548d6c0f9895bfe677c8e9cd5c` archive.
The binary SHA-256 was
`583273fe8f65f02cd8bc52775ebc12b8070675567b3747966b0be69f28373755`.
The libclang SHA-256 was
`7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5`.
The sibling checkout's local effect-collection changes were reviewed separately.

```sh
export KIR_KENBI="<path-to-kenbi>"
export KENBI_LIBCLANG="<path-to-libclang>"
go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(Kenbi|FloatingMathConstant(s|Extent|Rejections)|FloatingMath(Differential|BindingAndRejections|Modules|Library|OwnershipSequencing)|FloatingNeighbors|FloatingConstant(Shapes|Rejections|sFreestanding)|IntegerLayoutConstant(s|Extent|Rejections)|ConstantExtent(sDifferential|Rejections))$' \
  -skip '/CompilerMemory$' -count=1 -v -timeout=25m
go test -buildvcs=false ./kir \
  -run '^Test(Floating(Math|Neighbor|Integer|BitCast)|BitCastContract)' -count=1 -v
```

The package LSan runtime control encountered ptrace and skipped. The same
matrix and table were then emitted with `pomec`, compiled with
`-fsanitize=leak -fno-pie -no-pie` and run outside ptrace with
`LSAN_OPTIONS=exitcode=23`. The ASan/UBSan frontend used
`ASAN_OPTIONS=detect_leaks=1:halt_on_error=1` in that environment.
