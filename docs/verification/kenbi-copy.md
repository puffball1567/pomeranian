# Kenbi verification of independent Box copies

The fixture copies an integer Box, a Box containing a long string and
a Box returned by a side-effecting call. It mutates the original and
duplicate integer Boxes separately, mutates the duplicate string and
checks that evaluation of the temporary initializer increments its
counter once. The handwritten C++ reference uses independent
`std::unique_ptr` owners for the same operations.

| Check | Result |
| --- | --- |
| KIR and C++ output | KIR retained all three copy declarations. Generated C++ shared one annotated allocation helper and used it at three call sites. |
| Kenbi copy flows | Both the allocation helper and the adopting Box wrapper were reported as verified, with empty blocker lists. |
| C++ parity | Generated and handwritten C++ both printed `42` and exited with status 0. |
| Native gate | Ownership, bounds and initialization covered 41 reported function-name entries. All eleven modeled memory functions were verified. |
| Rejections | Nine cases blocked both `emit` and `run` before native compilation. An existing output artifact was preserved. |
| ASan and UBSan | Clean at `-O0` and `-O2`. |
| Valgrind | Zero errors and zero bytes in use at exit at both optimization levels. |
| LeakSanitizer | The runtime reported a ptrace restriction and the standalone check was skipped. |

The negative cases cover scalar inputs, misplaced or repeated annotations,
multiple declarations on one line, moved inputs and missing or unverified
Kenbi evidence. The checker capability probe detects an unreleased copy
from an opaque native producer. Rejected inputs and static controls were
never compiled or run.

## Checker revision

The verified tool was Kenbi 0.1.3 at
`a4904057fae7ddc7533c46cb9bef37d60eb74958`, with SHA-256
`b6a46e1ce6c136e79f67d70c6c434cf48d3624732e59540e334ec0df7d14b557`.
The checker covered all 219 C++ frontend translation units before
compilation, with 707 reported function-name entries and zero Red results.
The environment was Linux x86-64, Clang 14.0.0 and Valgrind 3.18.1.

Focused KIR, checker and CLI tests passed. Ownership transfer, owned
results, review notes, comment parsing, pointer nullability, compiler
commands and workflow regressions also passed with the selected checker.
See the [JSON results](kenbi-copy.json) for hashes, flow evidence,
diagnostics and memory checks.

```sh
python3 scripts/verify-kenbi-copy.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --report build/kenbi-copy.json
```
