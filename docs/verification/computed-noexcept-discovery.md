# Computed noexcept in native discovery

The [Pomeranian fixture](../../internal/cppfrontendtest/testdata/automatic_noexcept_imports/main.pome)
imports two scalar C++ functions from a registered header without a catalog.
The [header](../../internal/cppfrontendtest/testdata/automatic_noexcept_imports/api.hpp)
uses a build definition, a target type size, and a nested `noexcept` expression.
The same functions are selectable through `pomeranian-bindings`, which now
accepts repeatable `-D` flags.

Live discovery checks the exact `noexcept` function pointer with Clang using
the same header, definitions, include paths and target as the declaration query.
Potentially throwing declarations and a changed project definition are rejected
before a catalog or C++ file is returned. AST-only catalog generation rejects
computed exception specifications because it lacks the Clang signature check.

## Verification

Linux x86-64 with Clang 14.0.0, GCC 11.4.0, and Valgrind 3.18.1.

| Check | Result |
| --- | --- |
| Frontend Kenbi | Ownership, bounds, and initialization covered 246 translation units and 867 reported function-name entries at file scope in batches of up to 25 files. Zero Red findings and zero unsafe vouches. |
| Native source Kenbi | The same checks covered 32 entries in the generated unit, 3 in the separately checked header, and 1 in the handwritten reference. Zero findings and zero unsafe vouches before native compilation. |
| Public CLI | `pomec emit`, `check`, `build`, and `run` accepted the fixture. `pomeranian-bindings -D` emitted both bindings for the true build definition. Both interfaces rejected the false build definition without returning a partial artifact. |
| Native comparison and memory checks | The generated program and handwritten C++ returned `42` with Clang at `-O0` and `-O2` and GCC at `-O2`. ASan, UBSan, and Valgrind passed at both optimization levels. Full Valgrind logging at `-O2` confirmed zero errors and zero bytes in use at exit. Standalone LSan passed at `-O2` outside the ptrace-restricted sandbox. |
| Regressions | Fifteen frontend groups passed, including inline namespaces, scalar and class discovery, enum imports, and verified native imports. The binding discovery, source compiler, native build, Kenbi gate, and CLI Go packages passed. |

## Checker identity

Kenbi 0.3.4 was built with Nim 2.2.10 and checksums 0.2.2 from release
commit `52894c197c3debf26fea3b5af6edeb6406eca02d`, source tree
`62dfb037f6f86dca23a2648793218374a9d41a6a`. It reports Ubuntu Clang
14.0.0-1ubuntu1.1. Executable SHA-256
`3c614858c33a962f47c68bd96dc2841d712be1156f52ba89297088d68ea07caa`.
The revision and source tree matched the previously verified 0.3.4 baseline.

## Reproduce

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendAutomaticComputedNoexceptImports$' -count=1 -timeout=20m
go test -buildvcs=false ./internal/cppbindings ./internal/bindingcli
```
