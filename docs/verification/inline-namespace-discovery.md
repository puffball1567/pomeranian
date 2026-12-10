# Inline namespace discovery and Kenbi 0.3.4

The [automatic import fixture](../../internal/cppfrontendtest/testdata/automatic_inline_imports/main.pome)
uses the public `vendor` and `vendor::math` namespace spellings to import
functions and resolve typedefs from `vendor::v2` in the
[C++ header](../../internal/cppfrontendtest/testdata/automatic_inline_imports/api.hpp).
It also imports through two levels of inline namespace nesting and an
inline namespace reopened by a later declaration. The fixture configures
the header in `cppHeaders` and uses no manual catalog.

The [handwritten C++20 reference](../../internal/cppfrontendtest/testdata/automatic_inline_imports/reference.cpp)
and generated program returned `42`. An explicit discovery plan selected
each distinct overload through the same public name. The tests reject
conflicting overloads, including equal signatures on distinct functions,
and a function in an unrelated ordinary namespace.

## Verification

Linux x86-64 with Clang 14.0.0, GCC 11.4.0, and Valgrind 3.18.1.

| Check | Result |
| --- | --- |
| Frontend Kenbi | File-scope ownership, bounds, and initialization covered 246 translation units and 867 reported function-name entries in batches of up to 25 files. Zero Red findings and zero unsafe vouches. |
| Native source Kenbi | The same axes covered 33 entries in the generated unit, 6 in the separately checked header, and 1 in the handwritten reference. Zero findings and zero unsafe vouches. Checks ran before native compilation. |
| Public CLI | `pomec emit`, `pomec check`, and `pomec run` accepted the fixture. The public command matrix passed three examples, six input rejections, ten Red rejections, and the target selection checks. |
| Report rejection | `emit`, `check`, and `build` rejected both missing reports and reports with unsafe vouches. Each check preserved the prior artifact. |
| C++ comparison and memory checks | Output matched with Clang at `-O0` and `-O2` and GCC at `-O2`. ASan, UBSan, and Valgrind passed at both levels. Full Valgrind logging at `-O2` confirmed zero errors and zero bytes in use at exit. Standalone LSan passed at `-O2` outside the ptrace-restricted sandbox. |
| Regressions | Fifteen frontend groups passed, including existing scalar imports, class and enum discovery, and verified native imports. The C++ bindings, source compiler, native build, Kenbi gate, CLI, and coverage-report Go packages passed. |

## Checker identity

Kenbi 0.3.4 was built with Nim 2.2.10 and checksums 0.2.2 from release
commit `52894c197c3debf26fea3b5af6edeb6406eca02d`, source tree
`62dfb037f6f86dca23a2648793218374a9d41a6a`. It reports Ubuntu Clang
14.0.0-1ubuntu1.1. Executable SHA-256
`966cebbef2b1183dd01e5cb7dfb4500ce5936817be9153d330fe2a6b6f429afc`.
The release commit changes packaging and documentation relative to the
previously reviewed `36efe2a475af3f04dd9a3e4e88bd2a8c017a3b39`. The
checker changes since v0.3.3 address tracked reference-counted storage.
The newly discovered functions transfer scalar values by value.

## Reproduce

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendAutomaticInlineImports$' -count=1 -timeout=20m
```
