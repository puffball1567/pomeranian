# Kenbi verification of explicit local Box moves

The fixture marks one Box declaration and two assignments. It moves
integer and long-string payloads, replacing an existing owner on both
assignments. An additional case reassigns a moved-from binding and
reads its new Box.

| Check | Result |
| --- | --- |
| KIR and C++ output | All three markers survived lowering. C++ emitted `std::move` at each marked site. |
| C++ parity | Generated and handwritten C++ printed `42` and exited with status 0. The reassignment case also printed `42`. |
| Optimized assembly | Clang emitted byte-identical `-O2` assembly for the main fixture with and without the source annotations. |
| Native gate | Ownership, bounds and initialization covered 39 reported function-name entries. All eight modeled memory functions were verified. |
| Rejections | Eight cases stopped both `emit` and `run` before native compilation. The previous output artifact was preserved. |
| ASan and UBSan | Clean at `-O0` and `-O2`. |
| Valgrind | Zero errors and zero bytes in use at exit at both optimization levels. |
| LeakSanitizer | The runtime reported a ptrace restriction and the standalone check was skipped. |

The checker detects a double move through a line-level `@move` on an opaque
native call. A second static control covers C++ RAII move tracking. In
three additional static probes, inserting a read of the moved-from Box
after a generated move produced `USE_AFTER_MOVE` at the inserted read.
Rejected inputs and static controls were never compiled or run.

## Checker revision

The verified tool was Kenbi 0.1.3 at
`a4904057fae7ddc7533c46cb9bef37d60eb74958`, with SHA-256
`96ae097e8b66ec87913a813c46e3c5a2443af302c6cc853b4f56f92c483b50f8`.
The checker covered all 219 C++ frontend translation units before
compilation, with 707 reported function-name entries and zero Red results.
The environment was Linux x86-64, Clang 14.0.0 and Valgrind 3.18.1.

Focused KIR, checker and CLI tests passed, along with copy, owned-result,
parameter-transfer, comment, compiler-command and workflow regressions.
See the [JSON results](kenbi-move.json) for hashes, diagnostics, assembly
identity and memory checks.

```sh
python3 scripts/verify-kenbi-move.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --report build/kenbi-move.json
```
