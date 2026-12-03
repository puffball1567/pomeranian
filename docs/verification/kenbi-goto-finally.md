# Kenbi verification of rejected Box insertion cleanup

Pomeranian lowers a marked indexed insertion to two native paths. An
accepted position transfers the Box to its array. A rejected position jumps
to the annotated cleanup label and releases the fresh payload before
returning `false`. The cleanup occurs first in the generated function so
Kenbi analyzes the release before the success-path adoption.

The fixture checks middle and end insertion, a negative index, the largest
`uint64` index and an out-of-range string insertion. A counter checks that
rejected insertions still evaluate their payloads. The handwritten C++
reference uses vectors of values for an independent check of the results.
The memory runs exercise the actual Box owners in the generated code.

| Check | Result |
| --- | --- |
| KIR transport | Five marked source statements retain their obligations, including a standalone call inside a block. |
| Generated scope | File-wide ownership, bounds and initialization covered 49 function-name entries. Kenbi modeled 12 memory functions, marked 11 verified and reported zero Red. |
| Cleanup flows | Both concrete functions, for `int64` and `string`, were Verified with no blockers. |
| Static control | Replacing the jump to cleanup with an early return produced `FINALLY_BYPASSED` for both payload allocations. The control ran only in Kenbi. |
| C++ parity | The generated and handwritten programs printed `42` and exited with status 0. |
| Build rejection | Six source or checker-report cases stopped both `emit` and `run` before native compilation and preserved the previous artifact. |
| ASan and UBSan | Zero diagnostics at `-O0` and `-O2`. |
| Valgrind | Zero errors and zero bytes in use at exit for the frontend and generated code. At `-O2`, annotated and ordinary insertion both made 17 allocations and 17 frees and allocated 77,184 bytes. |
| LeakSanitizer | The standalone `-O2` retry printed `42` and exited with no diagnostics outside the ptrace restriction. |

## Checker revision

The release checker was Kenbi 0.1.3 at
`bb924492a246047a574002e8fbdded2153b686ca`, on Linux x86-64 with Clang 14.0.0
and Valgrind 3.18.1. The checker passed all 219 frontend translation units
before compilation (710 reported function-name entries, zero Red).
Box adoption and backward-jump regressions passed. A combined program using
`@adopts` and `@goto_finally` for the same Box payload also returned `42`.

The [JSON results](kenbi-goto-finally.json) record the binary and fixture
fingerprints, verified flows, rejection cases and memory results.

```sh
python3 scripts/verify-kenbi-goto-finally.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --kenbi-revision bb924492a246047a574002e8fbdded2153b686ca \
  --report build/kenbi-goto-finally.json
```

For the standalone LeakSanitizer retry, the same driver and checker emitted
the fixture. Clang built it with `-O2 -g -fsanitize=leak -fno-pie -no-pie`. It ran
outside the ptrace restriction with `LSAN_OPTIONS=exitcode=23`.
