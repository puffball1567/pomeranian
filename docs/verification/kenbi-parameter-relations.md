# Kenbi parameter relation verification

The example exercises all four comparison spellings, an inclusive relation
with equal arguments, a strict guard and a guard that takes its fallback path.
It forwards a relation into another function and checks two signed lower
bounds, including `-2147483648`.

| Check | Result |
| --- | --- |
| KIR transport | Two inclusive relations, two strict relations and two signed lower bounds |
| Handwritten C++ and generated C++ | Both printed `42` and exited with status 0 |
| Generated translation unit | 25 reported function-name entries, with full ownership, bounds and initialization scope |
| Negative cases | 11 cases failed both `emit` and `run` before native compilation. Existing C++ output was preserved. |
| ASan and UBSan | Clean at `-O0` and `-O2` |
| Valgrind Memcheck | Generated program and frontend both reported 0 errors and 0 bytes in 0 blocks at exit |
| LeakSanitizer | Skipped because the runtime reported a ptrace restriction |

The negative cases cover reversed arguments, equality under a strict
contract, equality under an insufficient guard, and a below-minimum
argument. In the selected Kenbi revision, a guard can retain a relation after
its upper operand is reassigned. KIR rejects reassigned arguments to these
contracts and writes to either related parameter in the annotated function.
The gate independently checks its inclusive and strict static controls so
a diagnostic for the scalar lower-bound control cannot satisfy either one.

Kenbi checked all 218 frontend translation units with 700 reported
function-name entries. The focused KIR and CLI tests, the original function
contract matrix and the public compiler-command and workflow matrices passed.

The run used Linux amd64, Clang 14.0.0, Valgrind 3.18.1 and Kenbi 0.1.3 built
from commit `976432d3064360050e8a3bfca5d5b001327be9aa`. The Kenbi executable
SHA256 was `86f641ca0c08022cc2169bbb82ac01c57a25a7c99b86297e0502ab9d95782f38`.
See the [JSON report](kenbi-parameter-relations.json) for input and tool
identities and the [source guide](../source-koichiro-annotations.md) for syntax.

```sh
python3 scripts/verify-kenbi-relations.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --report build/kenbi-parameter-relations.json
```
