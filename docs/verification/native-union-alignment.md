# Native union alignment

The [Pomeranian fixture](../../internal/cppfrontendtest/testdata/native_union_alignment/main.pome)
imports aligned union types from a [sibling module](../../internal/cppfrontendtest/testdata/native_union_alignment/types.pome).
It combines numeric and type-based alignment at the declaration and member
levels. A struct provides the alignment of `Payload` through a fixed array,
and a second struct takes its alignment from `Payload`. The
[handwritten C++20 reference](../../internal/cppfrontendtest/testdata/native_union_alignment/reference.cpp)
checks the layout and the same local union operations.

| Layout observation | Linux x86-64 result |
| --- | ---: |
| `Payload` size and alignment | 32 bytes each |
| `MemberAligned` size and alignment | 16 bytes each |
| `Packet` size and alignment | 32 bytes each |
| Each named `Payload` member offset | 0 bytes |
| Hosted and freestanding result at `-O0` and `-O2` | `262` |

The fixture reads the first member after empty-brace initialization,
initializes a different member from a function result, and switches active
members twice. Direct member initialization avoids the padding-clearing
`memset` that Clang 14 emitted for the over-aligned native initializer at
`-O0`. The compiler rejects a read through an inactive member. It also
rejects invalid alignment clauses and requests weaker than the union's or
member's required alignment. The freestanding fixture checks the array and
record caps of the alignment provider even when the union's own storage fits.

The public `pomec emit`, `pomec check`, `pomec run` and `pomec build -c`
commands passed in their respective profiles. The hosted GCC build also
matched the handwritten Clang reference at `-O2`. Both generated
freestanding objects passed the ELF audit and had no undefined symbols.

| Verification | Result |
| --- | --- |
| Frontend Kenbi | All 246 translation units and 866 reported function-name entries passed ownership, bounds and initialization analysis at file scope in batches of up to 25 units. Zero Red findings and zero unsafe vouches. |
| Generated C++ and reference | Kenbi ran before native compilation. Hosted and freestanding generated units reported 22 and 21 scoped entries, respectively. Both modes, the reference and the driver had zero findings and zero unsafe vouches. |
| ASan and UBSan | Hosted and freestanding comparisons passed at `-O0` and `-O2`. |
| LeakSanitizer | Both profiles passed at `-O2` outside the ptrace-restricted sandbox. |
| Valgrind 3.18.1 | Both profiles passed at `-O0` and `-O2` with zero errors and zero bytes in use at exit. The frontend also produced identical KIR under Memcheck with zero errors and zero bytes in use at exit. |
| Regressions | The three union frontend test groups passed after the initializer change. The broader structure and layout regression groups, focused KIR, native build, CLI and coverage-report checks also passed. |

## Checker identity

Kenbi `v0.3.3` was built with Nim 2.2.10 from release commit
`448aa9dfc8227cbf3736f71949ee596a72b0576f`, source tree
`a48e91404df1562428552afeabaf4315cd433abd`. It reported Ubuntu Clang
14.0.0-1ubuntu1.1 and executable SHA-256
`bb84d1cdb2c7b535ccd98b206d2f35bc5b1320bb9848d46270ae1a7379c66f0a`.
The local revision `44920cf6776b4831849418fca288a65cd81b46bc` and
working-tree edits were reviewed separately. The changes address
reference-counted storage and bulk copies. These fixtures use scalar
value storage.

## Reproduce

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeUnionAlignment(Rejections)?$' -count=1 -timeout=20m
```
