# Kenbi verification of counted C++ imports

The fixture imports two bindings to the same native function. One supplies
a zero-length array and the other supplies four elements. The catalog
expands each array into its pointer and element count, then reorders
the native arguments so that an independent integer parameter precedes
the pair. The Pomeranian comment binds the pointer and count by their
names in that reordered C++ declaration.

| Check | Result |
| --- | --- |
| KIR and generated C++ | Both bindings retained the pointer/count pair. The generated C++ contains one frozen C++ definition with the annotation, and both wrappers use it. |
| Native behavior | Generated C++ and the handwritten reference both printed `42` and exited with status 0. |
| Generated code | At `-O2`, writing the annotation in Pomeranian and writing it in the native header produced byte-identical assembly for the fixture. The assembly SHA-256 was `38ec731b2b73a58f5e46948d5b5a9374813b22bde8a939a6b86bc43a0c40d957`. |
| Native gate | The generated unit had 35 reported function-name entries and seven verified memory functions. Ownership, bounds and initialization covered the full unit. |
| Rejections | Nine cases failed both `emit` and `run` before invoking the native compiler. The previous output was preserved. |
| ASan and UBSan | Clean at `-O0` and `-O2`. |
| Valgrind | The generated program and the frontend's invalid-placement path reported zero errors and zero bytes in use at exit. |
| LeakSanitizer | The runtime reported a ptrace restriction, so the standalone check was skipped. |

Kenbi emitted `INAPPROPRIATE_BOUND` for a read guarded by `i <= count`,
including when an earlier native comment supplied a larger bound. The
driver also rejected an unrelated same-type count parameter, disagreement
between bindings to the same symbol, a missing borrow, an ambiguous
native comment and a checker report with the adapter's bounds scope removed.
The invalid paths only ran through static verification.

## Checker revision

The verified tool was Kenbi 0.1.3 at
`3f45850624e8407a42bdfa59a53bb874323cc543`, with SHA-256
`cd2e22d8ea645ef02aa565d79f6a592f9c520564bbfbbdbd8ab0a700dfe7b436`.
It checked all 219 C++ frontend translation units before compilation, with
706 reported function-name entries and zero Red results. Verification used
Linux x86-64, Clang 14.0.0 and Valgrind 3.18.1.

The focused KIR and native driver tests and the comment, reference-contract,
compiler-command and workflow regressions passed. See the
[JSON results](kenbi-counted-import.json) for exact tool and input hashes.

```sh
python3 scripts/verify-kenbi-counted-import.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --report build/kenbi-counted-import.json
```
