# Bounded whole-stdin verification

`readAllBytes` and `readAllText` return an owning value only on success.
The fixtures compare complete bytes, result flags and the position of stdin
after each call. [Pomeranian fixture](../../internal/cppfrontendtest/testdata/console_read_all.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/console_read_all_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | 13 cases matched, including empty input, a zero or negative limit, short and exact-fit input, multiple blocks, the 1 MiB default, overflow and a read error. Overflow consumes one extra byte and leaves the next byte available. A negative limit leaves the payload untouched. |
| ASan and UBSan | The text and binary success paths, overflow and read error matched the reference at `-O0` and `-O2`. The native regression also passed with Clang and GCC UBSan at `-O2`. |
| Valgrind | The four paths also passed at `-O0` and `-O2`, all with zero errors and zero live bytes. The frontend emitted identical KIR under Valgrind with 18,897 allocations and frees, zero errors and zero live bytes. |
| LSan | The four paths passed standalone LSan outside the ptrace-restricted test environment, with matching stdout and empty stderr. |
| Kenbi | File-wide ownership, bounds and initialization passed for 233 frontend translation units and 762 reported function-name entries. The generated program reported 70 names, six verified modeled memory functions, zero Red and zero unsafe vouches. |
| Regression | `pomec emit` (KIR and C++), `check`, `build` and `run` passed. Existing console output, line/byte input, binary I/O, partial I/O and console entrypoint tests also passed. |

The standalone memory checks used a 4,097-byte success payload containing all
256 byte values in each representation. The read error uses a directory file
descriptor as stdin. The KIR tests reject incorrect limit and result types and
unrelated metadata, and check that both operations are marked as I/O effects.

## Reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and Valgrind
3.18.1. Kenbi 0.2.0 was built in release mode from commit
`3c168d25d2c67392883c91e215f1eb905cb1f3fe`, excluding local checkout experiments.
Its executable SHA-256 was
`42b87b48162ac58b45cb439b87660cf8e205978f2e60f2994e0dc0c833a37ed7`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendConsoleReadAll' -count=1 -v -timeout=20m
```

The regression skips LSan when the runtime reports ptrace interference. The
standalone check compiled the Kenbi-checked executable source with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and ran it
with `LSAN_OPTIONS=exitcode=23`.
