# Native union control flow and floating-point members

The [floating-point fixture](../../internal/cppfrontendtest/testdata/native_union_floating/main.pome)
and its [handwritten C++20 reference](../../internal/cppfrontendtest/testdata/native_union_floating/reference.cpp)
returned `313261`. The checks compare the first member's positive zero from
empty braces, the bit pattern of a copied `float32` negative zero, the payload
of a copied quiet `float64` NaN, the value written before an exception, and
the native size, alignment and member offset of the union.

The [control-flow fixture](../../internal/cppfrontendtest/testdata/native_union_regions/main.pome)
and its [handwritten C++20 reference](../../internal/cppfrontendtest/testdata/native_union_regions/reference.cpp)
returned `1301`. They exercise zero and multiple loop iterations, a
`continue` backedge, case fallthrough, a switch selector that reads a member
before a case can change it, and a copy after the loop and first switch.
An independent local union changes its active member during the same regions.

The rejection tests cover reads after a member change on a loop backedge,
through a whole-union assignment, through switch fallthrough, and through an
exception transfer. The integer-only freestanding profile also rejects a
floating union as local storage, a layout query target, or an alignment
provider. These cases check compiler diagnostics before generating C++.

## Native verification

Linux x86-64, Clang 14.0.0, GCC 11.4.0 and Valgrind 3.18.1.

| Check | Result |
| --- | --- |
| Public CLI | `pomec emit`, `pomec check`, and `pomec run` accepted both fixtures. `pomec build -c` accepted the integer fixture in the freestanding profile at `-O0` and `-O2`. Both objects passed the ELF audit, linked against the C++20 reference and had zero undefined symbols. |
| Hosted differential | Both generated executables matched the references with Clang at `-O0` and `-O2` and with GCC at `-O2`. |
| Frontend Kenbi | The file-scope ownership, bounds and initialization reports covered 246 translation units and 866 reported function-name entries in batches of up to 25 units. Zero Red findings and zero unsafe vouches. |
| Generated C++ Kenbi | The same axes covered 44 entries in the floating executable, 21 in the integer executable, and 20 in the freestanding integer unit. Both references and the freestanding driver also passed. Zero findings and zero unsafe vouches across these files. Kenbi ran before native compilation. |
| Hosted ASan and UBSan | Both generated executables passed at `-O0` and `-O2`. |
| Freestanding ASan and UBSan | The integer unit passed at `-O0` and `-O2` under the reference driver. |
| Hosted LeakSanitizer | Both `-O2` executables passed outside the ptrace-restricted sandbox. |
| Valgrind Memcheck | Both hosted executables at `-O2` and the freestanding integer program at `-O0` and `-O2` completed with zero errors and zero bytes in use at exit. |
| Selected regressions | Thirteen frontend groups passed, including union initialization, copies, alignment, control flow and rejections, plus struct layout, fixed-array offsets, and exceptions. |

The freestanding dependency check applies to the generated core. Clang emits a
`memset` call for the handwritten reference's ordinary aggregate initialization
at `-O0`. The hosted comparison driver links the reference and generated core.

## Checker identity

Kenbi `v0.3.3` was built with Nim 2.2.10 and checksums 0.2.2 from release
commit `448aa9dfc8227cbf3736f71949ee596a72b0576f`, source tree
`a48e91404df1562428552afeabaf4315cd433abd`. It reports Ubuntu Clang
14.0.0-1ubuntu1.1. Executable SHA-256
`3d550ac6466928d02f15d5d1bde21a7a3311e58a9a73d9458e8a2f11e3504ef4`.
The local HEAD `0c9befdb9a7a5103fe71835e6827411c3b4dbb77`, tree
`6a249124abba369ace13693db42bc0898f86b11d`, was compared with the tagged
baseline. The newer local changes concern bulk operations and tracked
reference-counted storage. The union members and transfers here use scalar values.

## Reproduce

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeUnion(Floating(Profile)?|Region(s|Rejections))$' \
  -count=1 -timeout=20m
```
