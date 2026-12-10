# Native union loop joins

The [Pomeranian fixture](../../internal/cppfrontendtest/testdata/native_union_loops/main.pome)
and the [handwritten C++20 reference](../../internal/cppfrontendtest/testdata/native_union_loops/reference.cpp)
exercise zero iterations, several iterations with temporary changes to the
active member, and restoring a member with a whole-union assignment. They
cover `continue` through a switch, explicit breaks, nested switch breaks,
and copies after a `while (true)` loop. The lowered `for` and `do`/`while`
shapes use the same loop analysis. Both executables returned `42`.

Rejections cover an unsafe condition read after a normal backedge or a
`continue` from a switch or handler, loss of a copy source's active member
on a later iteration, and disagreement between condition-false and break
exits. A break through a protected block also checks the active member at
the point of transfer. These cases verify compiler diagnostics before C++
emission.

## Native verification

Linux x86-64 with Clang 14.0.0, GCC 11.4.0, and Valgrind 3.18.1.

| Check | Result |
| --- | --- |
| Public CLI | `pomec emit`, `pomec check`, and `pomec run` accepted the fixture. Both freestanding `pomec build -c` objects passed the ELF audit with zero undefined symbols at `-O0` and `-O2`. |
| C++ comparison | Hosted output matched with Clang at `-O0` and `-O2` and GCC at `-O2`. Both freestanding builds matched too. Separate drivers matched 64 runtime inputs for each of the four functions, comparing 256 individual results at each optimization level. |
| Frontend Kenbi | File-scope ownership, bounds, and initialization covered 246 translation units and 866 reported function-name entries in batches of up to 25 units. Zero Red findings and zero unsafe vouches. |
| Generated C++ Kenbi | The same checks covered 24 hosted and 23 freestanding reported entries before native compilation. The C++ references and comparison drivers also passed. Zero findings and zero unsafe vouches. |
| ASan and UBSan | Hosted and freestanding comparisons passed at `-O0` and `-O2`. |
| LeakSanitizer | The hosted `-O2` executable passed outside the ptrace-restricted sandbox. |
| Valgrind Memcheck | The hosted fixture passed at `-O0` and `-O2`. The freestanding runtime-input comparison had zero errors and zero bytes in use at exit at both levels. |
| Selected regressions | Twenty frontend groups passed, including union copies, members, alignment, floating-point, exceptions, switches and loops. |

## Checker identity

Kenbi `v0.3.3` was built with Nim 2.2.10 and checksums 0.2.2 from release
commit `448aa9dfc8227cbf3736f71949ee596a72b0576f`, source tree
`a48e91404df1562428552afeabaf4315cd433abd`. It reports Ubuntu Clang
14.0.0-1ubuntu1.1. Executable SHA-256
`8b4d6e38a0efd6db21b398d0af2b79b27934a82a3db3d730e245a6e4ed0269eb`.
The selected local checkout `36efe2a475af3f04dd9a3e4e88bd2a8c017a3b39`,
source tree `6a249124abba369ace13693db42bc0898f86b11d`, matched the
previously reviewed local revision. Its checker changes since the tag cover
tracked reference-counted storage. The union operations here use scalar members.

## Reproduce

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeUnionLoop(Joins|JoinRejections)$' \
  -count=1 -timeout=20m
```
