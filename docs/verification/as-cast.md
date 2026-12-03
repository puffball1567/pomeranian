# Explicit numeric `as` verification

The comparison covers fixed-width conversions, chained casts, expression
precedence, module and local aliases, a constrained generic, a default argument
and floating-point rounding. The effectful operand prints once per reached
cast, including when the surrounding statement discards its result.
[Pomeranian fixture](../../internal/cppfrontendtest/testdata/as_cast.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/as_cast_reference.cpp).

| Check | Result |
| --- | --- |
| C++ comparison | 23 stdout lines (142 bytes) matched, with empty stderr. Clang and GCC passed at `-O2` with UBSan. |
| ASan and UBSan | Generated program passed at `-O0` and `-O2`. |
| Valgrind | The generated program had four allocations and four frees at each optimization level. The frontend had 15,096 allocations and frees. Each run reported zero live bytes and zero errors. |
| LSan | The generated program passed a standalone run outside the ptrace-restricted test environment, with matching stdout and empty stderr. |
| Kenbi | File-wide ownership, bounds and initialization passed for 233 frontend translation units and 762 reported function-name entries. The generated executable source reported 82 names, six verified modeled memory functions, zero Red and zero unsafe vouches. |
| CLI | `pomec emit` (C++ and KIR), `check`, `build` and `run` passed. Formatting preserved the emitted KIR byte for byte. |

The chained cast `(value as int8) as int64` produced byte-identical KIR and
C++ to `int64(int8(value))` in the same module.

Six static rejection cases cover floating-to-integer conversion, boolean/string
operands, a boolean target, an unknown type and `as const`.

## Reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and Valgrind
3.18.1. Kenbi 0.2.0 was built in release mode from commit
`3c168d25d2c67392883c91e215f1eb905cb1f3fe`, excluding local checkout edits.
The executable SHA-256 was
`7c07adf47a8eab23c0705c680b271d38ed6d604ae111b91f5eb3664eade5411e`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendAsCast' -count=1 -v -timeout=20m
```

The regression test skips LSan when the runtime reports ptrace interference.
The standalone run compiled the Kenbi-checked C++ with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and ran it
with `LSAN_OPTIONS=exitcode=23`.
