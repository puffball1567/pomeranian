# Hosted binary console verification

`readBytes`, `writeBytes` and `writeErrorBytes` use independently owned
`Array<uint8>` values. The [source fixture](../../internal/cppfrontendtest/testdata/console_bytes.kirsrc)
interleaves bulk reads with byte and line reads. Its independent C++ reference
uses iostreams. See the [binary stream contract](../cpp-console.md#binary-streams).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All 9,113 stdout bytes and four stderr bytes matched for the primary input. The program preserved a 9,000-byte payload containing every byte value, including NUL and 255. The comparison covered source-order reads, empty operations, a rejected negative limit, a short final block and the following EOF. |
| Stream errors | A directory descriptor supplied as stdin and writes directed to Linux `/dev/full` both produced the same observable results as the reference. A separate glibc stream probe preserved three bytes read before an I/O error and reported two accepted bytes on a short write. |
| Allocation | The primary program requested up to 1,000,000 bytes after reading the 9,000-byte block. It received the four remaining bytes. Valgrind observed 140,707 total allocated bytes for the entire program at both optimization levels. The total includes the hosted runtime and transcript output. |
| Kenbi | File-wide ownership, bounds and initialization passed for 233 frontend translation units and 762 reported function-name entries. The generated fixture reported 68 entries, six verified modeled memory functions, zero Red and zero unsafe vouches. |
| Runtime memory | Clang and GCC UBSan passed for the primary fixture. ASan/UBSan and full Valgrind passed on the primary, read-error and write-error paths at `-O0` and `-O2`. The short-I/O probe also passed ASan/UBSan and Valgrind at `-O2`. Every Valgrind run ended with zero live bytes and zero errors. Standalone LSan passed on the three main paths outside the ptrace-restricted sandbox. |
| CLI and regression | `pomec emit`, `check`, `build` and `run` passed. Public command smoke tests rejected Red on ten paths. The regression batch covered binary I/O, existing console input and output, void entry selection and the source-to-C++ pipeline. |

## Reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and
Valgrind 3.18.1. Kenbi 0.2.0 was built from committed source
`3c168d25d2c67392883c91e215f1eb905cb1f3fe`, with executable SHA-256
`53c55be77381ce7ef72810f7130d5932261ff42ecf430046ab0a3cf34dfd85bb`.
The committed archive excludes local reference-counting experiments.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendConsoleBytes' -count=1 -v -timeout=20m
```

The [short-I/O adapter](../../internal/cppfrontendtest/testdata/console_bytes_partial.cpp)
uses temporary glibc cookie streams and restores the process's original
streams before exit. The regression test skips LSan when the runtime reports
ptrace interference. The standalone LSan runs compared the program's streams
after the sanitizer exited cleanly.

[Machine-readable verification](console-bytes.json)
