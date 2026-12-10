# Multiple native alignment clauses

The [Pomeranian fixture](../../internal/cppfrontendtest/testdata/native_struct_multiple_alignments/main.pome)
imports types with repeated `alignas(...)` clauses. The declarations mix
constant and type-based requests, put the strongest request first and
between weaker requests, and include a pair of zero requests. A field
uses the alignment of `uint64` and the packet uses the alignment of a
fixed array of native structs.

The [handwritten C++20 reference](../../internal/cppfrontendtest/testdata/native_struct_multiple_alignments/reference.cpp)
uses repeated `alignas` specifiers. Clang 14 selected the strongest
request. GCC 11.4 produced a different layout for the repeated
specifiers and failed the reference's static assertions. Generated C++
checks each nonzero request against the target in a constant expression
and emits a single `alignas` with the strongest value. Both Clang and GCC
compiled the generated hosted program and matched the Clang reference.

| Layout observation | Linux x86-64 result |
| --- | ---: |
| Packet alignment and size | 32 bytes each |
| `lanes` offset | 8 bytes |
| `tail` offset | 16 bytes |
| `Reverse` alignment | 64 bytes |
| Default alignment with two zero requests | 8 bytes |
| Hosted and freestanding result at `-O0` and `-O2` | `182` |

The frontend rejects an invalid clause even when another clause would
provide sufficient alignment. Native checks also reject a struct or
member whose strongest request would weaken its natural alignment.
The freestanding test checks that the fixed array named in an alignment
clause still counts against the configured array cap. These rejections
never execute the invalid source.

The public `pomec emit`, `pomec check`, `pomec run` and `pomec build -c`
commands passed in their respective profiles. The generated freestanding
objects passed the ELF audit and contained no undefined symbols.

| Verification | Result |
| --- | --- |
| Frontend Kenbi | All 246 translation units and 865 reported function-name entries passed ownership, bounds and initialization analysis at file scope in batches of up to 25 units. Zero Red findings and zero unsafe vouches. |
| Generated C++ and reference | Kenbi ran before native compilation. The hosted and freestanding generated units reported 23 and 25 scoped entries, respectively. Both modes and the handwritten reference passed with zero findings and zero unsafe vouches. |
| ASan and UBSan | Hosted and freestanding comparisons passed at `-O0` and `-O2`. |
| LeakSanitizer | Both profiles passed at `-O2` outside the ptrace-restricted sandbox. |
| Valgrind 3.18.1 | Both profiles passed at `-O0` and `-O2` with zero errors and zero bytes in use at exit. Memcheck also found zero errors and zero bytes in use at exit in the frontend, which emitted identical KIR. |
| Regressions | Thirteen selected frontend test groups passed. Focused KIR, source compiler, native build, CLI and coverage-report tests passed. |

## Checker identity

Kenbi `v0.3.3` was built with Nim 2.2.10 from release commit
`448aa9dfc8227cbf3736f71949ee596a72b0576f`, source tree
`a48e91404df1562428552afeabaf4315cd433abd`. It reported Ubuntu Clang
14.0.0-1ubuntu1.1 and executable SHA-256
`2729e3c5de6dcae342991937b918573a59cad37d73920bc24fdf7bd28fd1d1fb`.
The local checkout at `44920cf6776b4831849418fca288a65cd81b46bc`
was compared with the tag. The changes concern reference-counted storage
and documentation.

## Reproduce

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeStructMultipleAlignment(s|Rejections)$' \
  -count=1 -timeout=20m
```
