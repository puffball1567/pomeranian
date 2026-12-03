# Kenbi verification of Box adoption

The Pomeranian fixture annotates three pushes of fresh Boxes into two arrays.
It uses an `int64` payload twice and a heap-backed string once. It also calls
ordinary `push` in the same function. The integer initializer updates a counter
so the result checks that each initializer ran once. The handwritten C++
fixture uses vectors of `std::unique_ptr`.

| Check | Result |
| --- | --- |
| KIR and C++ placement | All three marked statements survive lowering. C++ shares one concrete hand-off per payload type. |
| Kenbi scope | Ownership, bounds and initialization covered 49 function-name entries. Kenbi modeled 12 memory functions, marked 11 verified and reported zero Red. |
| Ownership hand-off | Both flows from raw allocation to the adoption call were verified without blockers. Kenbi reported both concrete `@adopts(payload)` definitions as Green. |
| Static control | Kenbi detected `DOUBLE_FREE` at the inserted second release for each payload type. Only the checker saw these modified sources. |
| C++ parity | The generated and handwritten programs printed `42` and exited with status 0. |
| Build rejection | Seven source or checker-report cases stopped both `emit` and `run` before native compilation and preserved the existing output. |
| ASan and UBSan | Zero diagnostics at `-O0` and `-O2`. |
| Valgrind | Zero errors and zero bytes in use at exit for the frontend and generated program. At `-O2`, the annotated and ordinary-push versions both made 13 allocations and 13 frees and allocated 77,082 bytes. |
| LeakSanitizer | The standalone `-O2` retry printed `42` and exited with no diagnostics outside the ptrace restriction. |

The generated adoption definitions put the pointer into the array's RAII
owner. Kenbi's Green status records a checked body with library calls outside
its verified closure. The incoming transfer is independently required to be
Verified. This check applies to compiler-generated hand-offs on fresh Boxes.

## Checker revision

The release checker was Kenbi 0.1.3 at
`ff5e2d792ab2b99029ccba9829d556287c14ee56`. Before compiling the frontend,
the same binary checked all 219 frontend translation units under the three
mandatory axes (709 function-name entries, zero Red). The environment was
Linux x86-64 with Clang 14.0.0 and Valgrind 3.18.1.

The [JSON record](kenbi-adopts.json) includes the reports, binary fingerprints,
fixture hashes and rejection cases.

```sh
python3 scripts/verify-kenbi-adopts.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --kenbi-revision ff5e2d792ab2b99029ccba9829d556287c14ee56 \
  --report build/kenbi-adopts.json
```

The automated run recorded a ptrace restriction for its LeakSanitizer step.
For the retry, the same driver emitted the fixture with the Kenbi gate enabled.
The generated C++ was built with Clang using `-O2 -g -fsanitize=leak -fno-pie
-no-pie` and executed outside that restriction with `LSAN_OPTIONS=exitcode=23`.
