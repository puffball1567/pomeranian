# Computed noexcept on native methods

The [fixture](../../internal/cppfrontendtest/testdata/computed_method_noexcept/main.pome)
imports public C++ methods through a catalog generated from its
[selection plan](../../internal/cppfrontendtest/testdata/computed_method_noexcept/selections.json).
Live discovery makes Clang check the generated exact member or function
pointer against the [header](../../internal/cppfrontendtest/testdata/computed_method_noexcept/api.hpp).
The pointer retains the selected overload's receiver qualifiers and requires
the method to be nonthrowing under the supplied preprocessor definitions.

The fixture covers mutable and const lvalues, a consuming rvalue receiver,
and a static function. It compares the individual method results and the final
output with [handwritten C++](../../internal/cppfrontendtest/testdata/computed_method_noexcept/reference.cpp).
Rejection cases change the header definition and request a throwing mutable
overload next to a nonthrowing const overload.

## Verification

Linux x86-64 with Clang 14.0.0, GCC 11.4.0, and Valgrind 3.18.1.

| Check | Result |
| --- | --- |
| Frontend Kenbi | Ownership, bounds, and initialization covered 246 translation units and 867 reported function-name entries at file scope in batches of up to 25 files. Zero Red findings and zero unsafe vouches. |
| Fixture header and reference Kenbi | Ownership, bounds, and initialization covered six reported function-name entries in the separately checked header and one in the handwritten reference. Zero findings and zero unsafe vouches. |
| Generated source Kenbi | Ownership, bounds, and initialization covered 39 reported function-name entries. Kenbi verified all six reported memory functions with zero Red findings and zero unsafe vouches before native compilation. |
| Catalog CLI | `pomeranian-bindings -D` emitted all six selections for the true definition and rejected the false definition with empty catalog output. |
| Compiler CLI | `pomec emit`, `check`, `build`, and `run` accepted the fixture. Reusing the catalog with the false definition failed the generated source gate and left no executable. |
| Native comparison | The handwritten C++ and generated programs printed `42` with Clang at `-O0` and `-O2`. The generated program also printed `42` with GCC at `-O2`. Both sources assert the individual method results. |
| Runtime memory checks | ASan, UBSan, and Valgrind passed at both optimization levels. Full Valgrind logging at `-O2` confirmed zero errors and zero bytes remaining at exit. The LSan subtest skipped inside the ptrace-restricted sandbox. A standalone LSan run of the same generated source at `-O2` completed successfully outside it. |
| Regressions | Fifteen frontend groups passed, including automatic imports, class discovery, object arguments, and verified imports. The binding discovery, source compiler, native build, Kenbi gate, CLI, and coverage report package tests passed. |

## Checker identity

Kenbi 0.3.4 was built with Nim 2.2.10 and checksums 0.2.2 from release
commit `52894c197c3debf26fea3b5af6edeb6406eca02d`, source tree
`62dfb037f6f86dca23a2648793218374a9d41a6a`. It reports Ubuntu Clang
14.0.0-1ubuntu1.1. Executable SHA-256
`705a05250c17431c717e5a6c22eae89e751eadb34e4433ad6e619c4abf9c802b`.
The revision and tree matched the previously verified Kenbi 0.3.4 baseline.

## Reproduce

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendComputedMethodNoexceptDiscovery$' -count=1 -timeout=20m
go test -buildvcs=false ./internal/cppbindings ./internal/bindingcli
```
