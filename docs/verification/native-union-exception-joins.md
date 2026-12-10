# Native union exception joins

The [Pomeranian fixture](../../internal/cppfrontendtest/testdata/native_union_exceptions/main.pome)
and the [handwritten C++20 reference](../../internal/cppfrontendtest/testdata/native_union_exceptions/reference.cpp)
cover a direct throw, a throwing helper, a rethrow after changing the active
member, a throw inside a loop and switch, and a protected body that breaks
without entering its handler. They read and copy union members both in the
handler and after the join. Both executables returned `357`.

The rejection tests cover throws on either side of a member-changing store,
a call that may throw before the store, disagreement between continuing normal
and exceptional paths, and a loop backedge that can change the active member
before a throw. They check compiler diagnostics before C++ is emitted.

## Native verification

Linux x86-64 with Clang 14.0.0, GCC 11.4.0, and Valgrind 3.18.1.

| Check | Result |
| --- | --- |
| Public CLI | `pomec emit`, `pomec check`, and `pomec run` accepted the hosted fixture. The integer freestanding profile rejected the source before emitting C++. |
| C++ comparison | The reference and generated programs matched with Clang at `-O0` and `-O2` and with GCC at `-O2`. Separate drivers compared the direct and nested exception paths for 64 runtime inputs at each Clang optimization level. |
| Frontend Kenbi | Ownership, bounds, and initialization checks covered 246 translation units and 866 reported function-name entries at file scope in batches of up to 25 units. Zero Red findings and zero unsafe vouches. |
| Generated C++ Kenbi | The same checks covered 35 entries in each generated translation unit and 6 in each reference, before native compilation. Zero findings and zero unsafe vouches. |
| ASan and UBSan | The hosted fixture passed at `-O0` and `-O2`. |
| LeakSanitizer | The hosted `-O2` executable passed outside the ptrace-restricted sandbox. |
| Valgrind Memcheck | The fixture passed at `-O0` and `-O2`. Full reports for the 64-input driver had zero errors and zero bytes in use at exit at both levels. |
| Selected regressions | Eighteen frontend groups passed, including native union copy, layout, region and switch tests, and the source error control-flow and rejection groups. |

## Checker identity

Kenbi `v0.3.3` was built with Nim 2.2.10 and checksums 0.2.2 from release
commit `448aa9dfc8227cbf3736f71949ee596a72b0576f`, source tree
`a48e91404df1562428552afeabaf4315cd433abd`. It reports Ubuntu Clang
14.0.0-1ubuntu1.1. Executable SHA-256
`daebc3b7057ed873a4892d919d1810c850070dcb2fa76af747c5b076a95b6316`.
The local checkout `36efe2a475af3f04dd9a3e4e88bd2a8c017a3b39` has the same
source tree `6a249124abba369ace13693db42bc0898f86b11d` as the previously
reviewed local revision. Its checker changes since the tag cover tracked
reference-counted storage. These union operations use scalar members.

## Reproduce

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeUnionException(Joins|JoinRejections)$' \
  -count=1 -timeout=20m
```
