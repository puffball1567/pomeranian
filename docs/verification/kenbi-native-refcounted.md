# Native reference-count verification

The [reference-count fixture](../../examples/koichiro-checks/native-refcounted/main.pome)
imports a scalar-result C++ adapter. The adapter borrows its input buffer,
creates a counted object, and reads that object through a helper that obtains
and releases its own share. The fixture exercises empty input, an early return
from the borrower, and the ordinary return. A separate C++ program using
`std::shared_ptr` provides the reference result.

| Check | Result |
| --- | --- |
| Directive inventory | 53 registered directive names match the release binary and its source registry. 52 have a verified Pomeranian source form. |
| Frontend gate | All 245 C++ translation units and 854 reported function-name entries passed file-wide ownership, bounds and initialization before compilation. |
| Adapter and public commands | `emit` preserved the contract through KIR and emitted one annotation for three bindings of the same native type. `check`, `build` and `run` passed. The generated translation unit reported 9 of 9 modeled memory functions verified, with zero Red findings. A variant with release calling `free` directly also passed `check` with the optional `destroy` field omitted. |
| Retained-share control | The checker rejected a borrowed parameter retained without a release. It reported `COUNT_LEAK` on the retain site with the contract's release function in the diagnostic. |
| Rejected native adapter | Omitting the release on the early return produced `COUNT_LEAK` and stopped `pomec build` before it invoked the C++ compiler. The existing output binary was preserved. A retain function that failed to increment the counter also failed verification. |
| Handwritten C++ comparison | Both executables printed `42` under Clang at `-O0` and `-O2`. |
| ASan and UBSan | Both executables passed at `-O0` and `-O2`. |
| Valgrind Memcheck | Both executables finished at `-O0` and `-O2` with zero bytes in use and zero errors. The instrumented frontend generated identical KIR with zero bytes in use and zero errors. |
| Standalone LeakSanitizer | Both executables passed at `-O2` outside the ptrace-restricted sandbox. |
| Configured C++ verification | A C++ `@verify(irq)` probe returned `unverified` with `UNSUPPORTED_EFFECT_MODEL`. |

The rejected programs were analyzed without compiling or executing them.
Runtime results apply to the exercised fixture and toolchain.

## Checker identity

Kenbi `v0.3.3` was rebuilt with Nim 2.2.10 from release commit
`448aa9dfc8227cbf3736f71949ee596a72b0576f`. The selected source tree
`a48e91404df1562428552afeabaf4315cd433abd` matches the local Kenbi checkout
at `603aa085bc93f27ff1a9630e4f9671fdb3502179`. The rebuilt executable
reported `kenbi 0.3.3 (Ubuntu clang version 14.0.0-1ubuntu1.1)` and had
SHA-256 `a6d67d69bd66af3ac797f51d5d6f5516dc598923b4a6455597e6538ad2d68302`.
The execution comparisons used Linux x86-64, Clang 14.0.0, and Valgrind 3.18.1.

## Reproduce

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./kir \
  -run '^TestCPPRefcountedRequiresMatchingNativeEvidence$' -count=1
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendRefcountedImport$' -count=1 -timeout=15m
python3 scripts/check-kenbi-annotation-inventory.py \
  --kenbi-source /path/to/kenbi-v0.3.3 --kenbi /path/to/kenbi
pomec run -kenbi /path/to/kenbi \
  -cpp-bindings examples/kenbi-checks/native-refcounted/bindings.json \
  examples/kenbi-checks/native-refcounted/main.pome
```

For the runtime matrix, use `pomec emit -executable` with the same source
and bindings, then compare its C++ output with the [handwritten
reference](../../examples/koichiro-checks/native-refcounted/reference.cpp).
Check both translation units with Kenbi before compiling. Use
`-fsanitize=address,undefined -fno-sanitize-recover=all -fno-pie -no-pie`
for the combined sanitizer run and `-fsanitize=leak -fno-pie -no-pie` for
standalone LSan. Run the ordinary binaries with
`valgrind --tool=memcheck --error-exitcode=99 --leak-check=full --show-leak-kinds=all --errors-for-leak-kinds=all`.
