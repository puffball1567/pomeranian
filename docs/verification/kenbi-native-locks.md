# Native mutex contract verification

Pomeranian accepts `@lock_class`, `@lock_order` and `@guarded_by` in the
verified C++ import profile. The fixture uses native POSIX mutexes to
exercise ordered acquisition and scalar field access. The lock order
and guarded field can be verified together or independently.
See the [import guide](../cpp-verified-imports.md#checking-native-mutexes-and-guarded-access).

## Checks

The driver verifies the frozen adapter and generated C++ before native
compilation. Kenbi must check the lock axis for the entire translation
unit and verify the adapter's memory flow. Its `LOCK_ORDER` advisory is
matched to the exact classes and location of the generated directive.
Unexpected findings and unsafe vouches continue to invalidate the report.

The checker verifies separate counterexamples for the acquisition order
and the guarded field. One swaps the mutex acquisitions and one removes
the sibling lock from the guarded access. The compiler requires the
corresponding error at the affected native operation. The counterexamples
are provided exclusively to the static checker.

## Results

| Check | Result |
| --- | --- |
| Generated C++ vs. handwritten C++ | Both printed `42`. The combined fixture and the separate guard-only and order-only variants agreed. |
| Kenbi on the generated C++ | All 7 modeled memory functions verified. Ownership, bounds, initialization and lock analysis covered 34 function entries. The expected order advisory appeared at the generated declaration. |
| Build and publication gates | In all 11 rejection cases, `emit` preserved an existing output file and `run` stopped before invoking the native compiler. Cases include reversed acquisition, an access after unlocking, a missing release and missing checker findings. |
| Generated C++ under ASan and UBSan | Passed at `-O0` and `-O2` with no diagnostics. |
| Generated C++ under Valgrind Memcheck | Passed at `-O0` and `-O2`, with two allocations, two frees and zero live bytes and errors at exit in each run. |
| Standalone LeakSanitizer | Passed at `-O2` with exit status 0 outside the ptrace-restricted sandbox. |
| Frontend under Valgrind Memcheck | Produced identical KIR with zero live bytes and errors at exit. |

The compiler and workflow command suites and the intrusive-list integration
suite also passed. The frontend passed the common Kenbi gate in six shards
covering all 219 C++ translation units before compilation. That frontend-only
check reported 711 function entries under the mandatory axes and zero modeled
memory functions. The generated fixture has the separate results listed above.

## Checker revision

The tested release binary was built from the existing verified Kenbi 0.2.0
revision `79b54d397f414e98f63806784702781e6f31882b`. Verification used Linux
x86_64, Clang 14.0.0, Go 1.26.10 and Valgrind 3.18.1.

## Reproduce

```sh
python3 scripts/verify-kenbi-native-locks.py \
  --driver /path/to/pomec \
  --kenbi /path/to/kenbi \
  --kenbi-revision 79b54d397f414e98f63806784702781e6f31882b \
  --report /tmp/pomec-kenbi-native-locks.json
```

The [JSON record](kenbi-native-locks.json) includes tool hashes, analysis scope,
rejected cases and sanitizer results. The fixture exercises local hosted
mutexes in one thread. Its static lock-order checks cover the modeled POSIX
operations in the adapter.
