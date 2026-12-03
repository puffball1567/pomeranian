# Native distinct-object verification

The checked C++ import profile accepts `@distinct(helper: first, second)`
for a private helper with two const pointers to initialized local scalars.
The compiler carries the declaration into the frozen C++ adapter and
requires a verified flow and two verified borrow contracts for that helper.
Kenbi also receives static controls for passing the same object twice and
passing pointers whose relationship is unknown. Both controls must fail at
the expected call site. See the [import guide](../cpp-verified-imports.md#checking-two-distinct-objects-at-a-native-call).

## Results

| Check | Result |
| --- | --- |
| Generated C++ and handwritten C++ | Both printed `42`. The fixture exercises empty and four-element buffers. |
| Kenbi on generated C++ | All 8 modeled memory functions verified, including the adapter and helper. File-wide ownership, bounds and initialization covered 36 function-name entries. |
| Rejected cases | All 10 cases stopped `run` before native compilation and preserved the existing `emit` artifact. Cases include repeated addresses, a missing helper borrow contract and checker findings on the wrong lines. |
| ASan and UBSan | Passed with no diagnostics at `-O0` and `-O2`. |
| Valgrind Memcheck | Passed at both optimization levels with zero live bytes and errors at exit. |
| Standalone LeakSanitizer | Passed at `-O2` outside the ptrace-restricted sandbox. |
| C++ frontend under Valgrind Memcheck | Produced identical KIR with zero live bytes and errors at exit. |

The frontend passed the Kenbi gate in six shards covering all 219
translation units before compilation. That check reported 712 function-name
entries and zero modeled memory functions. The generated program has the
separate results above.

## Checker revision

Kenbi 0.2.0 was rebuilt from committed revision
`bd1ad94dd04fb36040f0a51c336e8973f1047858`. This revision registers
`@distinct` and checks whether callees can invalidate storage reachable
through other paths. Pomeranian declares the reference effects of the
compiler-owned terminal primitive, scalar arithmetic, bounds guard and
scalar owner construction. The terminal primitive is protected against
preprocessor substitution.

The public compiler-command suite and the reallocation, pointer-result,
reference-contract and terminal suites passed with this checker. Verification
used Linux x86_64, Clang 14.0.0, Go 1.26.10 and Valgrind 3.18.1.

## Reproduce

```sh
python3 scripts/verify-kenbi-native-distinct.py \
  --driver /path/to/pomec \
  --kenbi /path/to/kenbi \
  --kenbi-revision bd1ad94dd04fb36040f0a51c336e8973f1047858 \
  --report /tmp/pomec-native-distinct.json
```

The [JSON record](kenbi-native-distinct.json) contains input and tool hashes,
the verified scopes, rejection cases and memory-test results.
