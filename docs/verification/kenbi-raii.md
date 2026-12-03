# Kenbi verification of automatic Box release

The fixture requests `@raii` with a `Box<string>` alias on a named function
and with `Box` on a lexical block. It moves a string owner and releases an
integer owner at block exit. Both annotations resolve to one marker on the
generated C++ Box type.

| Check | Result |
| --- | --- |
| KIR and C++ output | KIR preserved both requests. C++ emitted one `@raii(kir_owned_scalar)` annotation. |
| C++ parity | Generated and handwritten C++ printed `42` and exited with status 0. |
| Optimized assembly | Clang emitted byte-identical `-O2` assembly with the annotations enabled and removed. |
| Native gate | Ownership, bounds and initialization covered 39 reported function-name entries. All eight modeled memory functions were verified. The Box constructor had a verified flow with no blockers. |
| Rejections | Ten cases stopped `emit` and `run` before native compilation. The previous output artifact was preserved. |
| ASan and UBSan | Zero diagnostics at `-O0` and `-O2`. |
| Valgrind | Zero errors and zero bytes in use at exit at both optimization levels. |
| LeakSanitizer | The runtime reported a ptrace restriction and the standalone check was skipped. |

Kenbi reported `LEAK` for a static control whose destructor omitted a release.
A separate control inserted a read after the generated C++ move and reported
`USE_AFTER_MOVE` for the moved-from Box. The gate rejected reports missing the
control findings or a verified owner flow. The rejected inputs and static
controls were never compiled or executed.

## Checker revision

The verified tool was Kenbi 0.1.3 at
`a4904057fae7ddc7533c46cb9bef37d60eb74958`, with SHA-256
`b1a3772a6abf3de763bc2f00f1adcf2eb93a9ec6769039dfc0f7de261e165338`.
The checker covered all 219 C++ frontend translation units before
compilation, with 707 reported function-name entries and zero Red results.
The environment was Linux x86-64, Clang 14.0.0 and Valgrind 3.18.1.

See the [JSON results](kenbi-raii.json) for input and binary hashes,
diagnostics, assembly identity and memory checks.

```sh
python3 scripts/verify-kenbi-raii.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --report build/kenbi-raii.json
```
