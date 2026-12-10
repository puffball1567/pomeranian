# Native union member updates

The [integer fixture](../../internal/cppfrontendtest/testdata/native_union_updates/main.pome)
and its [handwritten C++20 reference](../../internal/cppfrontendtest/testdata/native_union_updates/reference.cpp)
compare compound arithmetic, bitwise updates, shifts, prefix and postfix
updates, and `uint8` wraparound. The fixture updates a 32-byte-aligned
union and checks a saved copy after activating other members. Both
executables returned `1296`.

The [hosted fixture](../../internal/cppfrontendtest/testdata/native_union_update_effects/main.pome)
and its [handwritten C++20 reference](../../internal/cppfrontendtest/testdata/native_union_update_effects/reference.cpp)
compare `float32` and `float64` updates, code with observable RHS effects,
and boolean short-circuit updates. The C++ reference implements `&&=` and
`||=` with conditional assignments. Both executables printed `start`,
`delta`, `bool`, and `33` on separate lines. The frontend lowers a
compound update to a checked read and write. When a sibling may have a
side effect, code generation stages the scalar and preserves the union's
local storage.

Rejection cases cover an uninitialized union, inactive numeric or boolean
members, immutable locals, wrong operand types, unsupported operators, and a
negative constant shift. They check diagnostics before C++ emission.

## Native verification

Linux x86-64 with Clang 14.0.0, GCC 11.4.0, and Valgrind 3.18.1.

| Check | Result |
| --- | --- |
| Public CLI | `pomec emit`, `pomec check`, and `pomec run` accepted both hosted fixtures. The integer fixture's freestanding `pomec build -c` objects passed the ELF audit with zero undefined symbols at `-O0` and `-O2`. |
| C++ comparison | Hosted output matched the handwritten references with Clang at `-O0` and `-O2` and GCC at `-O2`. The freestanding comparison also matched for 64 runtime inputs at each Clang optimization level. |
| Frontend Kenbi | Ownership, bounds, and initialization covered 246 translation units and 867 reported function-name entries at file scope in batches of up to 25 units. Zero Red findings and zero unsafe vouches. |
| Generated C++ Kenbi | The same axes covered 21 reported entries for the hosted integer unit, 88 for the hosted effects unit, and 20 for the freestanding unit. The C++ references and comparison drivers also passed. Zero findings and zero unsafe vouches before native compilation. |
| ASan and UBSan | Hosted fixtures and freestanding integer comparisons passed at `-O0` and `-O2`. |
| LeakSanitizer | Both hosted `-O2` executables passed outside the ptrace-restricted sandbox. |
| Valgrind Memcheck | Hosted fixtures passed at `-O0` and `-O2`. The freestanding runtime-input comparison reported zero errors and zero bytes in use at exit at both levels. |
| Selected regressions | Nineteen frontend groups passed across the regression run and targeted rerun, including unions, their update rejections, and native struct updates. |

## Checker identity

Kenbi `v0.3.3` was built with Nim 2.2.10 and checksums 0.2.2 from release
commit `448aa9dfc8227cbf3736f71949ee596a72b0576f`, source tree
`a48e91404df1562428552afeabaf4315cd433abd`. It reports Ubuntu Clang
14.0.0-1ubuntu1.1. Executable SHA-256
`1ed288bbae85be06ea4433333861ae157551fb5f15f65cfb91b514b44cc00893`.
The local checkout `36efe2a475af3f04dd9a3e4e88bd2a8c017a3b39`, source tree
`6a249124abba369ace13693db42bc0898f86b11d`, matched the previously reviewed
local revision. Its checker changes since the tag cover tracked reference
counts. These union operations use scalar value storage.

## Reproduce

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeUnionUpdate(s|Rejections)$' \
  -count=1 -timeout=20m
```
