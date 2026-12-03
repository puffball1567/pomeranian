# Checked integer operations in constant expressions

Module constants and pure fixed-array bounds can use `tryDiv`, `tryRem`,
`tryNeg`, `tryAbs`, `saturatingNeg`, `saturatingAbs`, `midpoint`, `tryGcd`
and `tryLcm`. The frontend folds these calls into scalar or checked record
values before producing KIR. The fold uses the operand's fixed width and
supports the same failure, saturation and rounding rules as runtime calls.

```ts
const Period: {ok: boolean, value: int64} = tryLcm(6, 7)
type Block = [Period.value]int64
```

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All 104 output rows (7,644 bytes) matched. The transcript contains 936 folded results across the eight fixed-width types, including success flags, signed extrema, zero divisors, zero LCM, unsigned maxima and overflow. The handwritten oracle calculates results with widened C++ arithmetic before checking the destination range. |
| KIR and CLI | The matrix checks that the folded operations produce no runtime KIR opcodes. The composition fixture uses a forward dependency, a lazy branch, a checked array extent and a constant table. `pomec emit`, `check`, `build` and `run` passed, and the fixture returned 42. The freestanding object had zero undefined symbols. |
| Regression control | Restoring the previous module-constant admission rule caused normal frontend rejection of the composition fixture. The control produced no KIR. |
| Compiler memory | Accepted and normally rejected inputs were checked with ASan/UBSan, LSan and full Valgrind. The compiler produced the same KIR or diagnostic in all modes. Valgrind reported zero errors and zero live bytes. |
| Generated memory | Clang ASan/UBSan and GCC UBSan matched the handwritten C++ transcript. Valgrind reported zero errors and zero live bytes at both `-O0` and `-O2`. Standalone LSan passed for the composition fixture. |
| Kenbi | The frontend passed file-wide ownership, bounds and initialization checks for 236 translation units and 810 reported function-name entries. Generated matrix C++ had 71 entries, six of six modeled memory functions verified, zero Red and zero unsafe vouches. The hosted and freestanding composition outputs reported zero Red. |
| Public commands | The public command matrix passed for quickstart, modules and native strings, including ten Red rejections and matching library client output. |
| Regressions | All 19 selected frontend tests and nine selected KIR tests passed. The frontend regressions covered existing integer constants and runtime operations, invalid constant contexts and freestanding tables. |

[Shape composition fixture](../../internal/cppfrontendtest/testdata/integer_operation_constants.kirsrc)
and [handwritten matrix reference](../../internal/cppfrontendtest/testdata/integer_operation_constants_reference.cpp).

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang and libclang 14.0.0,
GCC 11.4.0 and Valgrind 3.18.1. The Kenbi 0.3.0 release build came from
`0150f6db96fb55548d6c0f9895bfe677c8e9cd5c`, the same revision used for the
[fixed-width template verification](fixed-width-templates.md). Its
SHA-256 was
`107d7e2d9ed6a68a58eb97dc54e43cbb37b28646e33dc1c0a2e0e587c92c4fc4`.
The libclang SHA-256 was
`7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5`.

After a helper was moved, the frontend gate identified a bare Kenbi
marker that attached only to the first remaining function. An explicit
file directive restored ownership checking for the whole translation
unit. The ordinary and sanitizer frontend binaries matched their
respective pre-annotation hashes byte for byte.

```sh
export KIR_KENBI="<path-to-kenbi>"
export KENBI_LIBCLANG="<path-to-libclang>"
go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(Kenbi|IntegerOperationConstant(s|Extent|Rejections)|CheckedConstantsDifferential|ConstantIntrinsicsDifferential)$' \
  -count=1 -v -timeout=25m
go test -buildvcs=false ./kir \
  -run '^Test(Integer(Safe|NumberTheory)|PortableIntegerConstraintGenerics)' -count=1 -v
```

The test package skips LSan when ptrace interferes with its runtime
control. The standalone check ran the Kenbi-checked composition
executable built with `-fsanitize=leak` and the ASan/UBSan-instrumented
frontend with leak checking enabled, both without ptrace.
