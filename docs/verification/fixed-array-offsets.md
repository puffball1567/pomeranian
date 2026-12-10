# Fixed array offset queries

The [Pomeranian fixture](../../internal/cppfrontendtest/testdata/fixed_array_offsets/main.pome)
uses `offsetOf<T>()` with constant indices in standalone fixed arrays,
fixed array fields in records, and native struct array members. The
[handwritten C++20 reference](../../internal/cppfrontendtest/testdata/fixed_array_offsets/reference.cpp)
measures the offsets from actual objects and subobjects on Linux x86-64.

| Query | Offset in bytes |
| --- | ---: |
| `offsetOf<Matrix>([1][2])` | 10 |
| `offsetOf<Grid>([1])` | 48 |
| `offsetOf<Grid>([1][2])` | 80 |
| `offsetOf<Grid>([1][2].words[1])` | 84 |
| `offsetOf<Envelope>(samples[1][2])` | 24 |
| `offsetOf<Sample[1]>([0].words[0])` | 2 |

The generated code uses the target's element size as the stride in
`std::array`. A static assertion checks that the contiguous elements fill
the array object. Native struct array designators retain C++ `offsetof`,
including for a native field reached after indexing a `std::array`.
The layout checks run during compilation without reading a live object.

Ten invalid source paths were rejected before C++ generation. The cases
include out-of-bounds and empty arrays, runtime indices, missing fields,
and indexing a scalar. Freestanding checks also rejected an array-slot cap
below six or a record-field cap below eighteen for the fixture.

The hosted and freestanding comparisons both returned `248` at `-O0`
and `-O2`. GCC also matched the hosted Clang reference at `-O2`.
`pomec emit`, `pomec check`, `pomec run` and `pomec build -c` passed in
their respective profiles. Both generated freestanding objects passed
the ELF audit and had no undefined symbols.

| Verification | Result |
| --- | --- |
| Frontend Kenbi | All 246 translation units and 865 reported function-name entries passed ownership, bounds and initialization analysis at file scope in batches of up to 25 units. Zero Red findings and zero unsafe vouches. |
| Generated C++ and reference | Kenbi ran before native compilation. Hosted and freestanding generated units each reported 22 scoped entries. Both modes, the handwritten reference and the driver had zero findings and zero unsafe vouches. |
| ASan and UBSan | Hosted and freestanding comparisons passed at `-O0` and `-O2`. |
| LeakSanitizer | Both profiles passed at `-O2` outside the ptrace-restricted sandbox. |
| Valgrind 3.18.1 | Both profiles passed at `-O0` and `-O2` with zero errors and zero bytes in use at exit. The frontend produced identical KIR under Memcheck with zero errors and zero bytes in use at exit. |
| Regressions | Eleven selected frontend test groups passed, including existing native array offsets, alignment and bit casts. Focused KIR, source compiler, native build, CLI and coverage-report tests passed. |

## Checker identity

Kenbi `v0.3.3` was built with Nim 2.2.10 from release commit
`448aa9dfc8227cbf3736f71949ee596a72b0576f`, source tree
`a48e91404df1562428552afeabaf4315cd433abd`. It reported Ubuntu Clang
14.0.0-1ubuntu1.1 and executable SHA-256
`76dbbfb150a4b8e323f2ec33c7dfa6a008913049d1cbe73c764f1bad66cc7c7d`.
The local checkout at `44920cf6776b4831849418fca288a65cd81b46bc`
was compared with the tag. Its changes concern reference-counted storage
and documentation.

## Reproduce

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendFixedArrayOffset(s|Rejections)$' -count=1 -timeout=20m
```
