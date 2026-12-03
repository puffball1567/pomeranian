# Kenbi verification of a Box hand-off through a native output pointer

A marked Box initializer allocates its payload once. The generated sender
stores the pointer through a compiler-owned output slot with `@escapes`.
A bridge declares the receiver's ownership with `@owns(*out)`, and a
concrete `@adopts` helper places it in the Box's RAII storage.

The fixture uses integer and heap-backed string payloads. It also returns a
Box from a source function with `@owns`, exercising the source owning-result
contract and the native output contracts in the same unit.

| Check | Result |
| --- | --- |
| KIR and C++ | Four marked initializers retained their annotations and shared one generated sender and receiver per payload type. |
| Generated scope | File-wide ownership, bounds and initialization covered 48 function-name entries. All 14 modeled memory functions were Verified, including the two senders and two receivers. |
| Contract report | Both internal `@owns(*out)` bridges were Green. The source `@owns` result was Verified. The gate also checks the bridge definitions and requires the sender and receiver flows to be Verified. |
| Static controls | Kenbi reported `ESCAPE_UNCHECKED` when the store annotation was removed and `LEAK` when the receiver failed to claim the payload. The controls ran only in Kenbi. |
| C++ parity | The generated and handwritten RAII programs printed `42` and exited with status 0. A separate scoped-enum Box smoke check also printed `42`. |
| Build rejection | Eight source or report cases stopped `emit` and `run` before native compilation and preserved the previous artifact. |
| ASan and UBSan | Zero diagnostics at `-O0` and `-O2`. |
| Valgrind | Zero errors and zero bytes in use at exit for the frontend and generated code. Annotated and ordinary Box initialization at `-O2` both made seven allocations and seven frees and allocated 77,005 bytes. |
| LeakSanitizer | The standalone `-O2` retry printed `42` with no diagnostics outside the ptrace restriction. |

## Checker revision

The release checker was Kenbi 0.2.0 at
`540d4289b72b79c6dfee06bed91acdde09acb5be`. This revision updates the release
date in the changelog. All 219 frontend translation units passed it before
compilation (711 function-name entries, zero Red). The compiler and workflow
command checks passed, including 10 public Red rejections. The tagged-union,
cleanup and native return-provenance suites also passed. The environment was
Linux x86-64 with Clang 14.0.0 and Valgrind 3.18.1.

The [JSON results](kenbi-escapes.json) contain the binary fingerprints, verified
flows, static diagnostics, rejection cases and memory results.

```sh
python3 scripts/verify-kenbi-escapes.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --kenbi-revision 540d4289b72b79c6dfee06bed91acdde09acb5be \
  --report build/kenbi-escapes.json
```

For the LeakSanitizer retry, the same driver and checker emitted the fixture.
Clang built it with `-O2 -g -fsanitize=leak -fno-pie -no-pie`. It ran outside
the ptrace restriction with `LSAN_OPTIONS=exitcode=23`.
