# Kenbi verification of compiler-owned terminal paths

A standalone `assert(...)` or `trap()` can request `@goto_noreturn`.
The compiler emits the jump and its target in the same lexical scope.
A failing assertion reaches that target, while a successful assertion
continues normally. This preserves the original trap behavior and the
lifetime of surrounding owners on the successful path.

Kenbi interprets a marked target as terminal. The compiler gate verifies
that each generated label calls the compiler trap and that the macro
guards are present. The build also analyzes marked and unmarked controls
with a live heap allocation at the jump. Only the checker sees those controls.

| Check | Result |
| --- | --- |
| KIR and C++ | Three assertions and one explicit trap retain their annotations and receive four distinct native labels. |
| Generated scope | File-wide ownership, bounds and initialization covered 33 function-name entries. Kenbi verified all 10 modeled memory functions. |
| Static controls | The marked control's ownership flow was Verified. Removing the marker produced `UNSTRUCTURED_GOTO` at the jump. |
| Terminal substitution | A CLI run with a macro that replaces `kir_trap` failed at Kenbi's parse step before invoking the native compiler. |
| C++ parity | The generated and handwritten C++ programs printed `42` and exited with status 0 on the successful path. |
| Build rejection | Six source or report cases stopped both `emit` and `run` before native compilation and preserved the previous artifact. |
| Freestanding smoke check | A scalar-only source assertion passed Kenbi and built to an x86-64 relocatable object. |
| ASan and UBSan | Zero diagnostics at `-O0` and `-O2` on the successful path. |
| Valgrind | Zero errors and zero bytes in use at exit for the frontend and generated code. At `-O2`, annotated and ordinary assertions both made two allocations and two frees. |
| LeakSanitizer | The standalone `-O2` retry printed `42` and exited with no diagnostics outside the ptrace restriction. |

Every runtime fixture exercised successful inputs. Termination behavior was
checked through the compiler-owned target, Kenbi and the native syntax check.

## Checker revision

The release checker was Kenbi 0.1.3 at
`bb924492a246047a574002e8fbdded2153b686ca`, on Linux x86-64 with Clang 14.0.0
and Valgrind 3.18.1. The checker passed all 219 frontend translation units
before compilation (711 reported function-name entries, zero Red).
The checked cleanup and backward-jump regressions also passed.

The [JSON results](kenbi-goto-noreturn.json) record binary fingerprints,
static diagnostics, rejection cases and memory results.

```sh
python3 scripts/verify-kenbi-goto-noreturn.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --kenbi-revision bb924492a246047a574002e8fbdded2153b686ca \
  --report build/kenbi-goto-noreturn.json
```

For the standalone LeakSanitizer retry, the same driver and checker emitted
the fixture. Clang built it with `-O2 -g -fsanitize=leak -fno-pie -no-pie`. It ran
outside the ptrace restriction with `LSAN_OPTIONS=exitcode=23`.
