# Kenbi verification of callback target sets

The fixture initializes a local callback to one named function and replaces
it in a branch with a second permitted function. Both targets receive a
string by value. A handwritten C++ program performs the same two calls and
prints their combined result.

| Check | Result |
| --- | --- |
| KIR and C++ output | The two resolved names appear on the native declaration and on the pointer snapshot used for invocation. |
| Native gate | Ownership, bounds, initialization and lock analysis covered 42 reported function-name entries. All six modeled memory functions were verified. Kenbi rejected an excluded initializer in the gate's static copy. |
| Native reassignment control | Assigning a third target in the emitted C++ produced `UNDECLARED_FN_TARGET`. |
| C++ parity | Both executables printed `42` and exited with status 0. |
| Optimized assembly | The fixture produced identical Clang `-O2` assembly with and without the annotation. |
| Rejections | Nine cases stopped before native compilation and preserved the previous output artifact. |
| ASan and UBSan | Zero diagnostics at `-O0` and `-O2`. |
| Valgrind | Zero errors and zero bytes in use at exit for the frontend and for generated C++ at both optimization levels. |
| LeakSanitizer | The runtime reported a ptrace restriction and the standalone check was skipped. |

The gate validates the modified declaration by both line and target name.
The modified sources and rejected source inputs are checked without native
compilation or execution.

## Checker revision

The verified tool was a release build of Kenbi 0.1.3 at
`d9e89722850ac13b8d838cfb2a9d7f87255e121e`, with SHA-256
`a8de17f8b4e777b2a0f0d8555a307eee760f2018742b49b1ef6b31b724e6d87c`.
The checker covered all 219 C++ frontend translation units before compilation,
with 709 reported function-name entries and zero Red results. The environment
was Linux x86-64, Clang 14.0.0 and Valgrind 3.18.1.

See the [JSON results](kenbi-calls.json) for resolved names, rejections,
the assembly digest and memory checks.

```sh
python3 scripts/verify-kenbi-calls.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --report build/kenbi-calls.json
```
