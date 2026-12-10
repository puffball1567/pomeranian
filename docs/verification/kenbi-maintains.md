# Kenbi assignment preservation verification

The source example updates a parameter with a constant lower bound. It tests
a literal assignment, a guarded parameter and a guarded value computed in a
separate binding. The native run covers equality with the lower bound and a
signed addition that wraps from the maximum `int64` value to the minimum.
The guard keeps that wrapped value out of the assignment.

| Check | Result |
| --- | --- |
| KIR transport | Three assignment annotations survived lowering, on one constant and two variable operands |
| Generated and handwritten C++ | Both printed `42` and exited with status 0 |
| Generated translation unit | Kenbi reported full ownership, bounds and initialization scope for 22 function-name entries |
| Rejected inputs | 10 cases stopped both `emit` and `run` before native compilation. The prior C++ output was preserved. |
| ASan and UBSan | Clean at `-O0` and `-O2` |
| Valgrind Memcheck | The generated program and frontend each reported 0 errors and 0 bytes in 0 blocks at exit |
| LeakSanitizer | Skipped because the runtime reported a ptrace restriction |

The selected Kenbi revision can retain a lower-bound fact from a guard
after the guarded binding is reassigned. Pomeranian validates that a
binding used as the source of a `@maintains` assignment is never reassigned
in that function. The gate has a separate static control for an annotated
assignment that breaks its lower bound.

All 218 frontend translation units passed the gate, with 700 reported
function-name entries. The focused KIR and native command tests, the
earlier function-contract and relation matrices, and the public CLI
compiler-command and workflow regression scripts passed.

The run used Linux amd64, Clang 14.0.0, Valgrind 3.18.1 and Kenbi 0.1.3 built
from commit `976432d3064360050e8a3bfca5d5b001327be9aa`. The checker binary
SHA256 was `c41312ec3a0de44067aba96115cfd90ef480d92f217ab7427b1b05659d7bfffa`.
See the [JSON report](kenbi-maintains.json) for tool and input hashes and
the [source guide](../source-koichiro-annotations.md) for the supported forms.

```sh
python3 scripts/verify-kenbi-maintains.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --report build/kenbi-maintains.json
```
