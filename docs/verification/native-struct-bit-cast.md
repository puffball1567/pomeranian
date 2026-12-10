# Native integer struct bit casts

The [Pomeranian fixture](../../internal/cppfrontendtest/testdata/native_struct_bit_cast/main.pome)
reinterprets a 20-byte struct containing a nested struct and fixed arrays. It
casts through a byte array and a second struct, checks the round trip byte by
byte, and verifies both directions of an eight-byte struct/integer cast.
The all-ones input also checks signed and unsigned fields at their boundaries.
The [handwritten C++20 reference](../../internal/cppfrontendtest/testdata/native_struct_bit_cast/reference.cpp)
performs the conversions with `std::bit_cast`.

On Linux x86-64, the hosted executable and the freestanding comparison driver
both printed `24759` at `-O0` and `-O2`. The generated freestanding objects
passed the ELF audit and had no undefined symbols. The public `pomec emit`,
`pomec check`, `pomec run` and `pomec build` commands accepted the fixture in
their respective profiles.

The frontend and KIR independently check whether the operands have equal
field byte counts. Generated C++ checks that the target sizes equal those
counts and that both operands have unique, trivially copyable object
representations. Negative tests rejected mismatched sizes, boolean and
floating-point fields, and a non-byte array operand. The native check also
rejected padding from member layout and explicit alignment, without
executing code containing either invalid cast.

| Verification | Result |
| --- | --- |
| Frontend Kenbi | 246 translation units and 865 reported function-name entries, checked in batches of up to 25 units. Ownership, bounds and initialization ran at file scope. Zero Red findings and zero unsafe vouches. |
| Generated C++ and reference | Kenbi ran before native compilation. Ownership, bounds and initialization covered 22 reported entries in the hosted generated unit and 24 in the freestanding unit. Both units, the handwritten reference and the driver had zero findings and zero unsafe vouches. |
| ASan and UBSan | Both profiles passed at `-O0` and `-O2` while preserving the reference result. |
| LeakSanitizer | Both profiles passed at `-O2` outside the ptrace-restricted sandbox. |
| Valgrind 3.18.1 | Both profiles passed at `-O0` and `-O2` with zero errors and zero bytes in use at exit. The frontend also emitted identical KIR under Memcheck with zero errors and zero bytes in use at exit. |
| Regression tests | Eleven selected frontend test groups passed with the checker gate run in batches. They cover struct casts and layout, alignment, scalar casts, and freestanding bits and arrays. LeakSanitizer subtests used their runtime availability check. |

## Checker identity

Kenbi `v0.3.3` was rebuilt with Nim 2.2.10 from release commit
`448aa9dfc8227cbf3736f71949ee596a72b0576f`, source tree
`a48e91404df1562428552afeabaf4315cd433abd`. The checker reported Ubuntu
Clang 14.0.0-1ubuntu1.1. The checker binary SHA-256 was
`659c31b47834ced7315cc8d07ff6ca3e9579366fca58b24f859fd1c18823cde6`.
The newer local revision `2078d87ad657ca7a19150a89e263b3d283c123c7` and
working-tree changes were reviewed for applicability. Those changes affect
reference counting. The cast uses fixed-width value storage.

## Reproduce

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeStructBitCast(Rejections)?$' -count=1 -timeout=20m
```
