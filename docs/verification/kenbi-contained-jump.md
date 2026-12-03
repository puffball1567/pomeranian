# Contained native jump verification

The checked C++ import profile accepts `@longjmps` and `@longjmps_to`
together for a private helper that jumps to a local landing in its adapter.
The fixture exercises normal return, a taken jump and a jump with an empty
input buffer. See the [import guide](../cpp-verified-imports.md#checking-a-non-local-jump-contained-in-a-native-adapter).

The compiler limits the adapter tail to a `setjmp` return branch, a direct
helper call and a scalar return. This keeps the jump within native code and
avoids writes to automatic variables between saving the environment and
using it. Kenbi checks two copies of the frozen source that respectively
omit the jump declaration and destination. The driver requires the
corresponding error at the native jump or call site. The copies are passed
exclusively to the static checker.

## Results

| Check | Result |
| --- | --- |
| Generated C++ and handwritten C++ | Both printed `104`. The separate always-jump helper variant printed the expected `114`. |
| Kenbi on generated C++ | All 7 modeled memory functions verified. Ownership, bounds and initialization covered 36 function-name entries. |
| Rejected cases | All 9 cases stopped `run` before native compilation, and `emit` preserved the existing output. Cases include the wrong jump buffer, a bypassed landing, an intervening write and checker findings on the wrong lines. |
| ASan and UBSan | Passed at `-O0` and `-O2` with no diagnostics. |
| Valgrind Memcheck | Passed at `-O0` and `-O2`. Both runs reported two allocations, two frees, and zero live bytes and errors at exit. |
| Standalone LeakSanitizer | Passed at `-O2` outside the ptrace-restricted sandbox. |
| C++ frontend under Valgrind Memcheck | Produced identical KIR with zero live bytes and errors at exit. |

The native lock hand-off and public compiler-command regression suites also
passed. Before native compilation the compiler's common Kenbi gate checked
all 219 frontend translation units in six shards. That frontend-only check
reported 712 function-name entries and zero modeled memory functions.

## Checker revision

Kenbi 0.2.0 was built from committed revision
`79b54d397f414e98f63806784702781e6f31882b`. The archive excludes local
changes to reference analysis and the draft `@distinct` directive. The
inventory and tests use the committed revision. The environment was
Linux x86_64, Clang 14.0.0, Go 1.26.10 and Valgrind 3.18.1.

## Reproduce

```sh
python3 scripts/verify-kenbi-contained-jump.py \
  --driver /path/to/pomec \
  --kenbi /path/to/kenbi \
  --kenbi-revision 79b54d397f414e98f63806784702781e6f31882b \
  --report /tmp/pomec-contained-jump.json
```

The [JSON record](kenbi-contained-jump.json) contains tool hashes, scope,
rejection cases and memory-check results.
