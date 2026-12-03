# Kenbi fixed-width contract verification

The source example covers `int8`, `int16`, `int32`, `uint8`, `uint16` and
`uint32`. It tests the signed minimum values, an inclusive unsigned
relation, a strict relation, and a lower bound above the signed 32-bit
maximum. Assignments exercise both annotated parameters and a fresh local
copy of an ordinary value after reassignment.

| Check | Result |
| --- | --- |
| KIR transport | All six new integer types retained their width and signedness |
| Generated and handwritten C++ | Both printed `42` and exited with status 0 |
| Generated translation unit | Kenbi reported full ownership, bounds and initialization scope for 28 function-name entries |
| Invalid inputs | 12 cases stopped both `emit` and `run` before native compilation. Existing C++ output was preserved. |
| ASan and UBSan | Clean at `-O0` and `-O2` |
| Valgrind Memcheck | The generated program and frontend each reported 0 errors and 0 bytes in 0 blocks at exit |
| LeakSanitizer | Skipped because the runtime reported a ptrace restriction |

KIR tests check that out-of-range literals are rejected before C++
conversion. The native matrix also rejects stale proofs built from a
reassigned parameter or local. The generated code uses separate expressions
for integer reads and assignment targets. At a contract call, a fresh
binding and guard can establish a bound on the updated value.

Kenbi checked all 218 frontend translation units, with 700 reported
function-name entries. The focused KIR and emitter tests, all four prior
contract matrices, and the public compiler-command and workflow matrices
passed. This run used Linux amd64, Clang 14.0.0, Valgrind
3.18.1 and Kenbi 0.1.3 built from commit
`f21584cde0dc028cde84a2a4557fe82af65af6f3`. The checker executable SHA256
was `10efaa694749ed17e578e25b9fbc215aef9357bcea85499755dde1fc4d29df3e`.
The [JSON report](kenbi-fixed-width.json) records tool and input hashes.
Earlier reports retain the hashes of the verification scripts as they
were when those runs were recorded.

```sh
python3 scripts/verify-kenbi-fixed-width.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --report build/kenbi-fixed-width.json
```
