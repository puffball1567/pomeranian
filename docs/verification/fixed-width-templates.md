# C++ fixed-width integer templates

The generated `integer`, `signedInteger` and `unsignedInteger` concepts
admit the native aliases for Pomeranian's signed and unsigned 8-, 16-,
32- and 64-bit types. The same integer families supply the integer
branches of the `number`, `ordered` and `comparable` constraints, including
comparability in private record fields.

[Pomeranian fixture](../../internal/cppfrontendtest/testdata/fixed_width_templates.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/fixed_width_templates_reference.cpp).

| Check | Result |
| --- | --- |
| Template participation | All eight native aliases passed compile-time probes for the full integer family, the matching signedness family, and the related number, ordered and comparable constraints. The integer family excluded bool, five distinct C++ character types, float and a scoped enum. Float remained available to number, ordered and comparable, and bool remained comparable. |
| Regression control | Restoring the standard C++ integral concepts caused all six bool and character-type assertions to fail. Kenbi rejected the control during static analysis. |
| Handwritten C++ comparison | All three lines (68 bytes) matched. Signed and unsigned additions crossed the width boundary at every width, forwarding through the integer and number templates. The fixture also checked ordering, floating addition and bool equality. |
| Memory | Clang and GCC UBSan passed at `-O2`, and Clang ASan/UBSan passed at `-O0` and `-O2`. Valgrind reported zero errors and zero live bytes at both optimization levels. Standalone LSan passed without ptrace. |
| Kenbi | The frontend gate checked 235 translation units and 804 reported function-name entries for ownership, bounds and initialization. The CLI-generated C++ had 91 entries, all six modeled memory functions verified, zero Red and zero unsafe vouches. |
| CLI and regressions | All 17 selected KIR tests and all 17 selected frontend tests passed, including freestanding records and native enum checks. `pomec emit`, `check`, `build` and `run` passed for the fixture. The public command matrix passed for quickstart, modules and native strings, with ten Red rejections and matching C++ and C ABI library client output. |

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang and libclang 14.0.0,
GCC 11.4.0 and Valgrind 3.18.1. The Kenbi 0.3.0 release build came from
`0150f6db96fb55548d6c0f9895bfe677c8e9cd5c`, the same revision as the
[comparable template verification](comparable-templates.md). Its SHA-256
was `d5aa0a56a8505a5b264d71ffb203e5bfd935ae00055966f2b13e2e1e07e92a1b`.
The libclang SHA-256 was
`7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5`.

```sh
export KIR_KENBI="<path-to-kenbi>"
export KENBI_LIBCLANG="<path-to-libclang>"
go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(FixedWidthTemplates|ComparableTemplates|PortableIntegerGenerics|SignedUnsignedIntegerGenerics|FreestandingRecords|NativeEnumsTraits|Kenbi)$' \
  -count=1 -v -timeout=25m
go test -buildvcs=false ./kir \
  -run '^Test(Portable(Integer|Comparable)ConstraintGenerics|OrderedConstraint|NumericConstraint|NativeEnumOrdering|Generic(Conversion|Builtin|Bit))' \
  -count=1 -v
```

The package LSan subtests skipped under ptrace. The standalone LSan check
used Kenbi-checked `pomec emit -executable` output compiled with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak`.
It matched the handwritten reference with empty stderr.
