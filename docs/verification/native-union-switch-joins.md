# Native union switch joins

The [Pomeranian fixture](../../internal/cppfrontendtest/testdata/native_union_switch/main.pome)
and the [handwritten C++20 reference](../../internal/cppfrontendtest/testdata/native_union_switch/reference.cpp)
both returned `271`. The fixture establishes a new active member through
explicit breaks and normal completion. It also covers same-member
fallthrough, a break through nested blocks, nested loop and switch breaks,
an early return, and a `continue` that resumes the surrounding loop. A
copy after the switch and a read after an early-return `if` use the joined
member facts.

Four rejection cases cover an unmatched selector, a nested break that
leaves a different member active, disagreement between direct dispatch
and fallthrough, and an ordinary default exit with a different active
member. These cases stop before generating C++.

## Native verification

Linux x86-64 with Clang 14.0.0, GCC 11.4.0, and Valgrind 3.18.1.

| Check | Result |
| --- | --- |
| Public CLI | `pomec emit`, `pomec check`, and `pomec run` accepted the fixture. `pomec build -c` produced freestanding objects at `-O0` and `-O2`. Both passed the ELF audit with zero undefined symbols. |
| C++ comparison | Hosted output matched the reference with Clang at `-O0` and `-O2` and with GCC at `-O2`. The freestanding comparison matched at both optimization levels. A separate driver called the generated switch helper and reference with 64 runtime selector values at both levels. |
| Frontend Kenbi | File-scope ownership, bounds, and initialization checks covered 246 translation units and 866 reported function-name entries in batches of up to 25 units. Zero Red findings and zero unsafe vouches. |
| Generated C++ Kenbi | The same checks covered 22 hosted and 21 freestanding entries before native compilation. The C++ reference, drivers, and separate runtime-input wrapper also passed. Zero findings and zero unsafe vouches across these files. |
| ASan and UBSan | Hosted and freestanding comparisons passed at `-O0` and `-O2`. |
| LeakSanitizer | The hosted `-O2` executable passed outside the ptrace-restricted sandbox. |
| Valgrind Memcheck | Hosted and freestanding comparisons passed at `-O0` and `-O2`. Full reports confirmed zero errors and zero bytes in use at exit for the hosted `-O2` program and both freestanding comparisons. |
| Selected regressions | Fifteen frontend groups passed, including switch joins, union copies and layout, fixed-array offsets, and exception handling. |

The ELF audit applies to generated freestanding objects. The hosted
comparison driver links the reference and generated object.

## Checker identity

Kenbi `v0.3.3` was built with Nim 2.2.10 and checksums 0.2.2 from release
commit `448aa9dfc8227cbf3736f71949ee596a72b0576f`, source tree
`a48e91404df1562428552afeabaf4315cd433abd`. It reports Ubuntu Clang
14.0.0-1ubuntu1.1. Executable SHA-256
`6745562d62f33caa7b25c0b40c988780e754a0e8a9f786a60579a7d731e663ba`.
The local HEAD `0c9befdb9a7a5103fe71835e6827411c3b4dbb77`, tree
`6a249124abba369ace13693db42bc0898f86b11d`, matched the previously reviewed
checkout. Its changes since the tag concern tracked reference-counted
storage. This feature uses scalar union members.

## Reproduce

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeUnionSwitch(Joins|JoinRejections)$' \
  -count=1 -timeout=20m
```
