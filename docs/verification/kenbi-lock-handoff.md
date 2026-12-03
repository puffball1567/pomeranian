# Native lock hand-off verification

The checked C++ import profile accepts `@acquires`, `@requires_lock` and
`@releases` for three native helpers in one adapter. The fixture passes a
pointer to its local counter record between the helpers. The helpers use
different parameter names and the same mutex field. Two source imports
exercise the adapter with empty and four-element read-only buffers.
See the [import guide](../cpp-verified-imports.md#checking-a-lock-hand-off-between-native-helpers).

Kenbi checks the frozen implementation and generated C++ with file-wide
lock analysis. The driver accepts the `REQUIRES_LOCK` notice only when
it matches the expected helper declaration, source location and operand.
The static controls must show that the checker catches a missing acquire
in the acquire helper, a missing unlock in the release helper and a call
made before the required mutex is held. The control files are provided
exclusively to Kenbi.

The fixture uses hosted POSIX mutexes in one thread. The static checks cover
the modeled operations and the identity of the mutex passed to the helpers.

## Results

| Check | Result |
| --- | --- |
| C++ behavior | The generated executable and the handwritten C++ reference both printed `42`. The fixture exercises the empty buffer before the four-element buffer. |
| Generated C++ under Kenbi | All 7 modeled memory functions verified. Ownership, bounds, initialization and lock checks covered 38 function entries. The expected precondition advisory appeared at the generated helper declaration. |
| Rejected cases | All 12 cases stopped `run` before invoking the C++ compiler and `emit` preserved an existing artifact. Cases included early returns that skip lock operations, a call before acquisition and omitted checker findings. |
| ASan and UBSan | Passed at `-O0` and `-O2` with no diagnostics. |
| Valgrind Memcheck | Passed at `-O0` and `-O2`. Both runs reported two allocations, two frees, zero live bytes and zero errors at exit. |
| Standalone LeakSanitizer | Passed at `-O2` with exit status 0 outside the ptrace-restricted sandbox. |
| C++ frontend under Valgrind Memcheck | Produced identical KIR with zero live bytes and zero errors at exit. |

The native lock regression suite and public compiler-command suite also passed.
Before compilation, all 219 frontend translation units passed the common
Kenbi gate in six shards. The frontend-only check reported 712 function
entries with mandatory ownership, bounds and initialization scope, and zero
modeled memory functions. The generated fixture has the separate results above.

## Checker revision

The tested release was built from the committed Kenbi 0.2.0 revision
`79b54d397f414e98f63806784702781e6f31882b`. The local checkout also had
uncommitted reference-analysis changes. The checker archive used for this
verification contains the committed source. The environment was Linux
x86_64, Clang 14.0.0, Go 1.26.10 and Valgrind 3.18.1.

## Reproduce

```sh
python3 scripts/verify-kenbi-lock-handoff.py \
  --driver /path/to/pomec \
  --kenbi /path/to/kenbi \
  --kenbi-revision 79b54d397f414e98f63806784702781e6f31882b \
  --report /tmp/pomec-kenbi-lock-handoff.json
```

The [JSON record](kenbi-lock-handoff.json) includes input and tool hashes,
analysis scope, rejected cases and memory-check results.
