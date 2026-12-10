# Fixed integer aggregate bit casts

The [multidimensional array fixture](../../internal/cppfrontendtest/testdata/aggregate_bit_cast/main.pome)
casts a 48-byte payload through `uint32[12]` and `uint8[48]`, checks every
element after restoring the original shape, and tests a signed scalar and
single-element array round trip. Its [C++20 reference](../../internal/cppfrontendtest/testdata/aggregate_bit_cast/reference.cpp)
uses nested `std::array` and `std::bit_cast`. A second
[Pomeranian fixture](../../internal/cppfrontendtest/testdata/aggregate_bit_cast/struct_arrays.pome)
casts between `Key[2]` and `uint32[4]` in both directions and compares the
result with a [handwritten C++20 implementation](../../internal/cppfrontendtest/testdata/aggregate_bit_cast/struct_arrays.cpp).

| Fixture | Linux x86-64 result at `-O0` and `-O2` |
| --- | ---: |
| Multidimensional arrays, hosted and freestanding | `78613` |
| Native struct arrays, hosted | `23927783596` |

The frontend and KIR independently check field and element byte counts.
The target C++ compiler verifies the size and object representation of both
operands. Invalid paths were rejected without execution. Tests cover size
mismatches, empty arrays, boolean and floating-point elements, a native
struct array with padding, and an array that exceeds the freestanding cap.
The public `pomec emit`, `pomec check`, `pomec run` and `pomec build -c`
commands accepted the fixtures in their respective profiles. Both freestanding
objects passed the ELF audit and had no undefined symbols. A native-build
test also checked that an unauditable object leaves the prior output intact.

| Verification | Result |
| --- | --- |
| Frontend Kenbi | All 246 translation units and 863 reported function-name entries passed ownership, bounds and initialization analysis at file scope. The gate ran in batches of up to 25 units. |
| Generated C++ and references | Kenbi ran before compilation. Both hosted generated units reported 22 scoped entries each and the freestanding unit reported 24. All reports showed zero findings and zero unsafe vouches. |
| ASan and UBSan | All three comparisons passed at `-O0` and `-O2`. |
| LeakSanitizer | All three comparisons passed at `-O2` outside the ptrace-restricted sandbox. |
| Valgrind 3.18.1 | All three comparisons passed at `-O0` and `-O2` with zero errors and zero bytes in use at exit. The frontend produced identical KIR under Memcheck for both fixtures and also reported zero errors and zero bytes in use at exit. |
| Regressions | Nine selected frontend test groups passed, including scalar and native struct bit casts and the freestanding array suites. Focused KIR, CLI, source compiler, native build and coverage-report checks passed. |

## Checker identity

Kenbi `v0.3.3` was built with Nim 2.2.10 from release commit
`448aa9dfc8227cbf3736f71949ee596a72b0576f`, source tree
`a48e91404df1562428552afeabaf4315cd433abd`. It reported Ubuntu
Clang 14.0.0-1ubuntu1.1 and executable SHA-256
`c06358ef87373606380ed17c32b0ba4069da340188765dfc4f1e854bd9f460b9`.
The local revision `2078d87ad657ca7a19150a89e263b3d283c123c7` and
working-tree changes were reviewed separately. The changes concern reference
counting. These casts use fixed-width value storage.

## Reproduce

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(AggregateBitCast|NativeStructBitCast)(Rejections)?$' \
  -count=1 -timeout=20m
```
