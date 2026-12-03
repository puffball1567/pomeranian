# Hosted console entry and flush verification

The fixture defines `main(): void` and uses the explicit flush functions from
`std/console`. Its independent C++ reference uses the standard iostreams.
See the [console contract](../cpp-console.md) and
[source fixture](../../internal/cppfrontendtest/testdata/console_main.kirsrc).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | The generated program matched all 24 stdout bytes and five stderr bytes and exited with status 0. The void driver added no output. |
| Buffered flush failure | With stdout directed to Linux `/dev/full`, `flush()` returned false. Both programs reported the same 20 stderr bytes and exited normally. |
| Entry selection | A valid zero-argument `result()` took precedence over `main()` and printed `42`. The frontend also verified a void main as the sole entry, accepted a constant named `result` alongside it, and rejected invalid entry signatures and flush arity. |
| Kenbi | File-wide ownership, bounds and initialization passed for 233 frontend translation units and 762 reported function names. The generated fixture had 46 reported function names, six verified modeled memory functions, zero Red and zero unsafe vouches. |
| Runtime memory | Clang and GCC passed UBSan at `-O2`. The ordinary and failed-flush paths passed ASan/UBSan and full Valgrind at `-O0` and `-O2`. Valgrind reported zero live bytes and zero errors in all four runs, with two allocations/frees on success and three on failure. Standalone LSan passed for the ordinary path outside the ptrace-restricted sandbox. |
| CLI and regression | `pomec emit`, `check`, `build` and `run` passed. Public command smoke tests rejected Red on ten paths. Seven targeted frontend groups passed. |

The first full frontend scan reached its ten-minute deadline while the host was
under load. The rerun used a temporary test-only 30-minute deadline and the
same checks. The rerun passed in 136 seconds.

## Reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and Valgrind
3.18.1. Kenbi 0.2.0 was built from committed source
`3c168d25d2c67392883c91e215f1eb905cb1f3fe`, with executable SHA-256
`ff425a4f1a7d47acb2613f2a260c7168d2a1544472ebc64cb924ccc98da35a40`.
The committed archive excludes local reference-counting experiments.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendConsoleMain' -count=1 -v -timeout=20m
```

[Machine-readable verification](console-main.json)
