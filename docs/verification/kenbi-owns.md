# Kenbi verification of owned Box results

The fixture returns a new `Box<int64>` on two branches and transfers an
existing Box through a function with both `@moves` and `@owns`.
The caller reads both results and releases them through the ordinary
owning destructors.

| Check | Result |
| --- | --- |
| KIR and C++ output | Both result contracts survived lowering. C++ stages the constructor expressions as named RAII values. |
| Kenbi contract report | Both `@owns` results and the accompanying `@moves` parameter were reported as verified. |
| C++ parity | Generated and handwritten C++ printed `42` and exited with status 0. |
| Native gate | Ownership, bounds and initialization covered 32 reported function-name entries. All nine modeled memory functions were verified. |
| Rejections | Nine cases blocked both `emit` and `run` before native compilation. An existing output artifact was preserved. |
| ASan and UBSan | Clean at `-O0` and `-O2`. |
| Valgrind | Zero errors and zero bytes in use at exit at both optimization levels. |
| LeakSanitizer | The runtime reported a ptrace restriction and the standalone check was skipped. |

The rejection cases cover non-Box results, a public entry, a duplicate
annotation, the output-parameter form, reuse of a moved owner and four
missing or invalid checker reports. A static control verifies that the
checker diagnoses use after moving a returned Box. Rejected inputs and
static controls were analyzed only. An isolated `@owns` fixture with
`@refcheck` also printed `42`.

## Checker revision

The verified tool was Kenbi 0.1.3 at
`3f45850624e8407a42bdfa59a53bb874323cc543`, with SHA-256
`bc4e63492b9f4995f659e954bb4870a4bfe19172a06991ff552c40ab36145d23`.
The checker covered all 219 C++ frontend translation units before
compilation, with 707 reported function-name entries and zero Red results.
The environment was Linux x86-64, Clang 14.0.0 and Valgrind 3.18.1.

The full fixture also passed with a separate build containing the local
CLI changes to `src/kenbi.nim`. The local source and binary hashes are
recorded in the [JSON results](kenbi-owns.json), along with the primary
fixture hashes, diagnostics and memory checks.

Focused KIR, checker and CLI tests passed, as did the `@moves`, review-note,
pointer-nullability, compiler-command and workflow regressions.

```sh
python3 scripts/verify-kenbi-owns.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi +  --report build/kenbi-owns.json
```
