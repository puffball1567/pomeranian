# Standalone fixed arrays of native structs

The [Pomeranian fixture](../../internal/cppfrontendtest/testdata/native_struct_array_values/main.pome)
imports a native struct and a fixed array type alias from a sibling source
module. It copies and replaces array elements and rows, updates scalar and
native C++ array members of those elements, and reads through returned
temporaries. The [handwritten C++ fixture](../../internal/cppfrontendtest/testdata/native_struct_array_values/reference.cpp)
uses `std::array` and compares the result and the order of observable calls.

The shared compiler gate checked all 245 C++ frontend translation units and
856 reported function-name entries for ownership, bounds and initialization
before compiling the frontend. Running the same checker in batches completed
the gate after the single invocation reached its deadline.

| Check | Result |
| --- | --- |
| Public commands | `pomec emit`, `check`, `build` and `run` passed. Kenbi reported 6 of 6 modeled memory functions verified and file-wide ownership, bounds and initialization over 81 function-name entries in the generated translation unit. |
| Handwritten C++ comparison | Clang 14.0.0 at `-O0` and `-O2` produced the same call sequence and result `37`. Checks include full array and row copies, the original after passing it by value, and empty array length. |
| ASan and UBSan | Both executables passed at `-O0` and `-O2`. |
| Valgrind Memcheck | Both executables passed at `-O0` and `-O2` with zero bytes in use and zero errors at exit. The frontend under Memcheck emitted identical KIR with zero bytes in use and zero errors. |
| LeakSanitizer | Both executables passed standalone LSan at `-O2` outside the ptrace-restricted sandbox. |
| Invalid source | Seven rejection cases cover immutable bindings, constant bounds, different native struct types, literal shape, expanded storage and public C ABI signatures. |
| Regression checks | Eight focused frontend test groups passed. The public driver also passed the native C++ array member, array length, scalar and generic fixed array, and checked `@refcounted` fixtures. The focused KIR, source-compiler, checker-gate and CLI suites passed. |

Runtime checks ran on Linux x86-64 with Valgrind 3.18.1. Invalid
source cases were rejected without executing them. The standalone array
profile is hosted. A freestanding build probe at `-O0` exposed a
libstdc++ exception helper dependency for `std::array::at`. Kenbi v0.3.3
also required additional bounds modeling for an exception-free subscript
implementation, so that implementation admitted this value type only in the
hosted profile.

The [subsequent freestanding implementation](freestanding-native-struct-arrays.md)
verifies a buffer-length contract on the array accessor and audits the resulting
native objects.

## Checker identity

The verifier was rebuilt from the Kenbi `v0.3.3` release commit
`448aa9dfc8227cbf3736f71949ee596a72b0576f`, source tree
`a48e91404df1562428552afeabaf4315cd433abd`. It reported
`kenbi 0.3.3 (Ubuntu clang version 14.0.0-1ubuntu1.1)` and had SHA-256
`eef50d05a2df856d6adc6aa8346010d398b549f3c1b57953ef255346645bb2b1`.
The local Kenbi branch at `603aa085bc93f27ff1a9630e4f9671fdb3502179` has the
same committed tree. Local changes to reference-count analysis were reviewed
separately from the release build.

## Reproduce

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeStructArrayValue(s|Rejections)$' -count=1 -timeout=20m
pomec run -kenbi /path/to/kenbi \
  internal/cppfrontendtest/testdata/native_struct_array_values/main.pome
```
