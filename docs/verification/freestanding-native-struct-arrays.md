# Freestanding fixed arrays of native structs

Freestanding C++ uses the same `std::array` value representation for standalone
fixed arrays. Its accessor passes `data()` and `size()` from the same
array to a helper with `@counted_by(buffer: length)`. The subscript runs
on the path where Kenbi verified `slot < length`. Signed indices are
checked before conversion. The public native build audits the generated
ELF object before publishing it.

The [Pomeranian fixture](../../internal/cppfrontendtest/testdata/freestanding_native_struct_array/main.pome)
compares value parameters and results, row replacement, nested native array
fields, signed and unsigned indices, and empty array length.
Its four cells use 12 scalar field units. The [handwritten C++ fixture](../../internal/cppfrontendtest/testdata/freestanding_native_struct_array/reference.cpp)
uses native arrays in value aggregates for the same defined inputs.

| Check | Result |
| --- | --- |
| Compiler gate | The shared gate covered ownership, bounds and initialization for all 245 C++ frontend translation units and 856 reported function-name entries before compilation. |
| Generated C++ | Kenbi verified file-wide ownership, bounds and initialization for 26 function-name entries, with zero findings and zero unsafe vouches. |
| Freestanding object audit | `pomec build -c -freestanding` passed the Linux x86-64 ELF audit at `-O0` and `-O2`. The generated objects had no undefined symbols or writable static storage. A scalar-only array object also had no undefined symbols at `-O0`. |
| Handwritten C++ comparison | Both optimization levels returned `70`. The fixture checks the original array after changing its copy and checks the assigned row. |
| ASan and UBSan | Comparison executables linked from instrumented objects passed at `-O0` and `-O2`. |
| Valgrind Memcheck | Comparison executables passed at `-O0` and `-O2` with zero errors and zero bytes in use at exit. The frontend emitted identical KIR under Memcheck with zero errors and zero bytes in use at exit. |
| LeakSanitizer | The linked comparison passed at `-O2` outside the ptrace-restricted sandbox. |
| Rejected cases | The four missing or insufficient cap combinations were rejected. A static control changing `slot < length` to `slot <= length` produced `INAPPROPRIATE_BOUND` without compiling or executing the control. |
| Regressions | Six focused frontend groups passed, including scalar and nested freestanding arrays, native structs and layout, and hosted native struct arrays. The focused KIR, source-compiler, checker-gate, native-build, CLI and coverage checks passed. |

Runtime checks use the hosted comparison driver to call the freestanding
objects. Object audits use separate, uninstrumented builds.

## Checker identity

Kenbi `v0.3.3` was rebuilt with Nim 2.2.10 from release commit
`448aa9dfc8227cbf3736f71949ee596a72b0576f`, source tree
`a48e91404df1562428552afeabaf4315cd433abd`. The selected executable
reported `kenbi 0.3.3 (Ubuntu clang version 14.0.0-1ubuntu1.1)` and had
SHA-256 `edaf3f371c887391574d251e5523c6ac3eeb66ded8512e1c5f01ab07b4cd43e8`.
The local checkout at `2078d87ad657ca7a19150a89e263b3d283c123c7`
contains post-release reference-count fixes. Additional local changes to
reference-count analysis were reviewed separately from the release build.

## Reproduce

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendFreestandingNativeStructArrays$' -count=1 -timeout=20m
pomec build -c -O 0 -freestanding -kenbi /path/to/kenbi \
  -freestanding-max-array-elements 4 -freestanding-max-record-fields 12 \
  -o /tmp/pomec-struct-arrays.o \
  internal/cppfrontendtest/testdata/freestanding_native_struct_array/main.pome
```
