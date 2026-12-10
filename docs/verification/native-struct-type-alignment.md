# Native struct alignment from a type

The [Pomeranian fixture](../../internal/cppfrontendtest/testdata/native_struct_type_alignment/main.pome)
imports `Packet` from a [type module](../../internal/cppfrontendtest/testdata/native_struct_type_alignment/types.pome).
`Packet` refers to a later `Carrier` declaration through `alignOf<Carrier[4]>()`.
The carrier takes its alignment from an
[imported `Boundary` type](../../internal/cppfrontendtest/testdata/native_struct_type_alignment/boundary.pome).
The packet's array field uses the target alignment of `uint64`.
The [handwritten C++20 reference](../../internal/cppfrontendtest/testdata/native_struct_type_alignment/reference.cpp)
uses C++ `alignas(type)` for the same declarations.

| Layout observation | Linux x86-64 result |
| --- | ---: |
| Packet alignment and size | 32 bytes each |
| `words` offset | 8 bytes |
| `words[1]` offset | 10 bytes |
| Hosted and freestanding result at `-O0` and `-O2` | `133` |

The type dependency is retained through KIR. The generated definitions precede
their `alignas(alignof(...))` users. The public `pomec emit`, `pomec check`,
`pomec run` and `pomec build -c` commands accepted the fixture for their
respective profiles. Both generated freestanding objects passed the ELF audit
and had no undefined symbols.

Static rejections cover string and managed record types, empty fixed arrays,
a cyclic type dependency, and alignment weaker than the target requires for
either the aggregate or a member. The freestanding profile also rejects
limits that exclude the alignment provider, even when the packet's own
fields fit. Invalid cases are checked without execution.

| Verification | Result |
| --- | --- |
| Frontend Kenbi | All 246 translation units and 864 reported function-name entries passed ownership, bounds and initialization analysis at file scope in batches of up to 25 units. Zero Red findings and zero unsafe vouches. |
| Generated C++ and references | Kenbi ran before compilation. The generated hosted and freestanding units reported 22 and 24 scoped entries, respectively. Both modes and the handwritten reference passed with zero findings and zero unsafe vouches. |
| ASan and UBSan | Hosted and freestanding comparisons passed at `-O0` and `-O2`. |
| LeakSanitizer | Both profiles passed at `-O2` outside the ptrace-restricted sandbox. |
| Valgrind 3.18.1 | Both profiles passed at `-O0` and `-O2` with zero errors and zero bytes in use at exit. The frontend produced identical KIR under Memcheck and reported zero errors and zero bytes in use at exit. |

## Checker identity

Kenbi `v0.3.3` was built with Nim 2.2.10 from release commit
`448aa9dfc8227cbf3736f71949ee596a72b0576f`, source tree
`a48e91404df1562428552afeabaf4315cd433abd`. It reported Ubuntu Clang
14.0.0-1ubuntu1.1 and executable SHA-256
`da699dcd8f9927167d201e820c00eca455d112afad9cf43ce802a27ed51031c9`.
The newer local checkout at `44920cf6776b4831849418fca288a65cd81b46bc`
was compared with the tag. Its changes concern reference-counted storage
and documentation.

## Reproduce

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeStructTypeAlignment(Rejections)?$' \
  -count=1 -timeout=20m
```
