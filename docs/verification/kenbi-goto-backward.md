# Kenbi verification of a backward jump

The compiler lowers a marked `while` to a pretest, a scoped body and one
annotated backward jump. The pretest allows zero iterations. The body's local
owners are destroyed before the jump or on a function return. One fixture
uses a Box local and an early return. A second function checks a scalar-only
loop.

| Check | Result |
| --- | --- |
| KIR transport | Two marked loops in separate functions retained their obligations. |
| Generated scope | File-wide ownership, bounds and initialization covered 34 function-name entries. All 10 modeled memory functions were verified. |
| Static controls | Removing the two generated markers produced `UNSTRUCTURED_GOTO` at both jump lines. The controls were analyzed without native compilation or execution. |
| File-wide scope | The three explicit `file` markers covered both functions of a two-function C++ unit placed immediately after the markers. |
| C++ parity | The generated and handwritten C++ programs both printed `42`, covering zero iterations, normal completion and an early return. |
| Build rejection | Six cases stopped both `emit` and `run` before native compilation and preserved the previous artifact. |
| ASan and UBSan | Zero diagnostics at `-O0` and `-O2`. |
| Valgrind | Zero errors and zero bytes in use at exit for the frontend and generated code. The annotated and ordinary versions both made two allocations and two frees at `-O2`. |
| LeakSanitizer | The standalone `-O2` retry printed `42` and exited with no diagnostics outside the ptrace restriction. |

The source annotation supports one marked top-level loop per function.
The loop must have a reachable back edge and cannot use `break` or
`continue` targeting that loop. It does not establish a loop bound.

## Checker revision

Kenbi 0.1.3 at `bb924492a246047a574002e8fbdded2153b686ca` adds explicit
file-level markers and improves reference tracking through array elements and
branches in closures. Pomeranian emits the explicit markers for whole-unit
checks, including the bounds and reference markers in native binding snapshots.
The checker passed all 219 frontend translation units before they were
compiled (710 reported function-name entries, zero Red).

The compiler and workflow command checks passed, including rejection of Red
results across ten public command paths. The Box adoption, native return
provenance and reference-contract regressions also passed. A separate CLI
run checked all six axes with the latest checker. The verified environment
was Linux x86-64, Clang 14.0.0 and Valgrind 3.18.1.

The [JSON results](kenbi-goto-backward.json) record the checker and binary
fingerprints, the static diagnostics and the memory runs.

```sh
python3 scripts/verify-kenbi-goto-backward.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --kenbi-revision bb924492a246047a574002e8fbdded2153b686ca \
  --report build/kenbi-goto-backward.json
```

For the standalone LeakSanitizer retry, the same driver and checker emitted the
fixture. Clang built it with `-O2 -g -fsanitize=leak -fno-pie -no-pie`. It ran
outside the ptrace restriction with `LSAN_OPTIONS=exitcode=23`.
