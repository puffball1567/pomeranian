# Hosted console verification

The fixture imports `std/console` both by name and as a namespace. It uses
all five output functions and composes console output with `std/text`.
The independent C++ reference uses `std::ostream`. See the
[console contract](../cpp-console.md) and
[test fixture](../../internal/cppfrontendtest/testdata/standard_console.kirsrc).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All 40 stdout bytes and 14 stderr bytes matched. Cases include empty output, empty lines, UTF-8, embedded NUL, byte 255 and literal percent sequences. Two effectful arguments printed once each, in source order. |
| Write failure | With unbuffered stderr directed to Linux `/dev/full`, `warn` returned false and the program completed normally. |
| Kenbi | File-wide ownership, bounds and initialization passed for 233 frontend translation units and 761 reported function-name entries. The generated fixture reported 114 names and six verified modeled memory functions, with zero Red and zero unsafe vouches. |
| Runtime memory | Clang and GCC passed UBSan at `-O2`. ASan/UBSan and full Valgrind both passed at `-O0` and `-O2`. Each Valgrind run reported four allocations, four frees, zero live bytes and zero errors. Standalone LSan passed outside the ptrace-restricted sandbox. |
| CLI and regression | `pomec emit`, `check`, `build` and `run` passed. Public command smoke tests rejected Red on ten paths. Nine targeted frontend groups passed, including both console groups. |

The console diagnostics cover missing and wrong-typed arguments. The KIR
checks also reject malformed operand types, results and metadata. Comparisons
retain the entry result's final stdout line.

## Reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and Valgrind
3.18.1. The Kenbi 0.2.0 release build used committed source
`3c168d25d2c67392883c91e215f1eb905cb1f3fe`, with executable SHA-256
`88557ab48bbb80949e5b53f5bae89aef0c7f34a8f35f55401fe409ecf0087acb`.
The committed archive excludes local reference-counting experiments in the
Kenbi checkout.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendStandardConsole' -count=1 -v -timeout=20m
```

The regression test skips LSan when its runtime reports ptrace interference.
The standalone run compared both streams after the sanitizer exited cleanly.

[Machine-readable verification](standard-console.json)
