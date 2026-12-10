# Native union copies

The [Pomeranian fixture](../../internal/cppfrontendtest/testdata/native_union_copy/main.pome)
uses local copy initialization, assignment to an uninitialized local,
reassignment, self-assignment, and copies inside a block and both arms of an
`if`. Its 64-byte-aligned union switches between an unsigned integer, a
signed integer and a boolean. A copied value remains readable after the
source activates another member.

The [handwritten C++20 reference](../../internal/cppfrontendtest/testdata/native_union_copy/reference.cpp)
uses ordinary union copy initialization and assignment. Pomeranian preserves
the active member in its local type facts and emits a scalar assignment to
that member at each copy site.

Static rejections cover uninitialized and branch-dependent copy sources,
inactive reads after a copy, immutable destinations and assignment across
different union types. The KIR test uses the same statement slice in two
branches and checks that each emitted copy uses its own active member.

On Linux x86-64, the hosted and freestanding comparisons both returned
`1836` at `-O0` and `-O2`. GCC matched the hosted Clang reference at `-O2`.
The public `pomec emit`, `pomec check`, `pomec run`, and `pomec build -c`
commands accepted the fixture in their respective profiles. Both generated
freestanding objects passed the ELF audit and had no undefined symbols.

| Verification | Result |
| --- | --- |
| Frontend Kenbi | All 246 translation units and 866 reported function-name entries passed ownership, bounds and initialization analysis at file scope in batches of up to 25 units. Zero Red findings and zero unsafe vouches. |
| Generated C++ and reference | Kenbi ran before compilation. The generated hosted and freestanding units reported 22 and 21 scoped entries, respectively. Both profiles, the C++ reference and driver reported zero findings and zero unsafe vouches. |
| ASan and UBSan | Hosted and freestanding comparisons passed at `-O0` and `-O2`. |
| LeakSanitizer | Both profiles passed at `-O2` outside the ptrace-restricted sandbox. |
| Valgrind 3.18.1 | Both profiles passed at `-O0` and `-O2` with zero errors and zero bytes in use at exit. The frontend produced identical KIR under Memcheck, also with zero errors and zero bytes in use at exit. |
| Regressions | Eight selected frontend test groups passed, covering Kenbi, fixed-array offsets, struct alignment, and union members, alignment, copies and rejections. |

## Checker identity

Kenbi `v0.3.3` was built with Nim 2.2.10 from release commit
`448aa9dfc8227cbf3736f71949ee596a72b0576f`, source tree
`a48e91404df1562428552afeabaf4315cd433abd`. It reported Ubuntu Clang
14.0.0-1ubuntu1.1 and executable SHA-256
`22c8c33c426bf1781e784e36706208e964758693a7a45b55a0b6ea8ba679167a`.
The local revision `0c9befdb9a7a5103fe71835e6827411c3b4dbb77` was compared
with the tag. Its newer checker changes concern reference-counted storage
and bulk copies. The generated union copies use scalar value storage.

## Reproduce

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeUnionCopy(Rejections)?$' -count=1 -timeout=20m
```
