# Kenbi verification of tagged scalar array reads

A marked scalar array read builds a local C++ tagged union with separate
present and empty members. Its native projection reads the payload after
checking the tag, then returns the ordinary Pomeranian `{ok, value}` result.
The lowering shares the ordinary array read's operand staging and range check.

| Check | Result |
| --- | --- |
| KIR and C++ | Nine marked reads retained their annotations. The emitter generated one concrete projection each for `boolean`, `float64` and `int64`. |
| Generated scope | Ownership, bounds, initialization and tagged-union checking covered 52 function-name entries. Kenbi verified all six modeled memory functions. |
| Static controls | Removing the tag check produced `TYPE_CONFUSION` on the payload read in all three projections. The modified code ran only in Kenbi. |
| C++ parity | Both programs printed `42` for the fixture, which checks valid reads, missing reads, signed and unsigned index limits, false and zero values, and the sign bit of floating-point negative zero. |
| Operand evaluation | A separate program used a Box-backed counter as the index producer. It printed `42` only when the index was evaluated exactly once. |
| Build rejection | Seven source or report cases stopped `emit` and `run` before native compilation and preserved the previous artifact. |
| ASan and UBSan | Zero diagnostics at `-O0` and `-O2`. |
| Valgrind | Zero errors and zero bytes in use at exit for the frontend and generated code. The annotated and ordinary reads at `-O2` both made five allocations and five frees and allocated 76,840 bytes. |
| LeakSanitizer | The standalone `-O2` retry printed `42` with no diagnostics outside the ptrace restriction. |

## Checker revision

The release checker was Kenbi 0.2.0 at
`29e528c02689a9feee249f835fbdf32ea389dbe2`. Compared with the previous
verified revision, the release commit changed package versions and release
documentation. All 219 frontend translation units passed the same release
checker before compilation (711 function-name entries, zero Red).
The compiler and workflow command checks passed, including 10 public Red
rejections. The native return-provenance and terminal-path suites also passed.
The environment was Linux x86-64 with Clang 14.0.0 and Valgrind 3.18.1.

The [JSON results](kenbi-variant.json) contain binary and source identities,
static diagnostics and memory results.

```sh
python3 scripts/verify-kenbi-variant.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --kenbi-revision 29e528c02689a9feee249f835fbdf32ea389dbe2 \
  --report build/kenbi-variant.json
```

For the LeakSanitizer retry, the same driver and checker emitted the fixture.
Clang built it with `-O2 -g -fsanitize=leak -fno-pie -no-pie`. It ran outside
the ptrace restriction with `LSAN_OPTIONS=exitcode=23`.
