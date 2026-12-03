# Hosted console input verification

The fixture uses the named and namespace forms of `std/console` imports.
The independent C++ reference uses `std::cin.get` and `std::getline`. See
the [input contract](../cpp-console.md#reading-stdin) and the
[source fixture](../../internal/cppfrontendtest/testdata/console_input.kirsrc).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All 36 transcript lines matched across three inputs. The transcripts contain 243 bytes for the unterminated final line, 235 bytes for an overlong final line, and 60 bytes for the stream error. Stderr was empty and exit status was zero. |
| Input boundaries | The comparison exercised byte values 0 and 255, source-order evaluation of two reads, an empty line at limit zero, an exact limit, an invalid limit, NUL, malformed UTF-8, CR preservation and repeated EOF. An 8,192-byte overlong line was discarded through LF and the next line was readable. An overlong final line reached EOF and reported the limit condition before a later call reported clean EOF. |
| Stream error | A directory descriptor supplied as stdin on Linux caused a read error. Both read APIs returned failure, and the reference and generated code produced matching transcripts. |
| Kenbi | File-wide ownership, bounds and initialization passed for 233 frontend translation units and 762 reported function-name entries. The generated fixture reported 56 names, six verified modeled memory functions, zero Red and zero unsafe vouches. |
| Runtime memory | Clang and GCC UBSan passed for the primary fixture. ASan/UBSan and full Valgrind passed for all three inputs at `-O0` and `-O2`. Each Valgrind run reported zero live bytes and zero errors. Standalone LSan passed for all three inputs outside the ptrace-restricted sandbox. |
| CLI and regression | `pomec emit`, `check`, `build` and `run` passed. Public command smoke tests rejected Red on ten paths. Nine targeted frontend groups passed, including input rejection tests and existing console and entry behavior. |

Valgrind observed 17 allocations and frees on the primary input, 26 on
the overlong final line, and three on the stream error, at both optimization
levels. The check includes return-value formatting and hosted runtime storage.

## Reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and
Valgrind 3.18.1. Kenbi 0.2.0 was built from committed source
`3c168d25d2c67392883c91e215f1eb905cb1f3fe`, with executable SHA-256
`1a1bbff03feb19242103d60810bbf831cba6d39a8b70bdd018bab0fe75663c6a`.
The committed archive excludes local reference-counting experiments.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendConsoleInput' -count=1 -v -timeout=20m
```

The regression test skips LSan when its runtime reports ptrace interference.
The standalone run compared the same transcripts after the sanitizer exited
cleanly.

[Machine-readable verification](console-input.json)
