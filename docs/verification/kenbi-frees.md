# Kenbi verification of automatic Box parameter release

The fixture consumes a string Box and an integer Box on a normal or early
return. A separate void function consumes an integer Box and raises a source
error handled by the caller.
The handwritten C++ reference uses by-value `std::unique_ptr` parameters
and matches the observed result across the three paths.

| Check | Result |
| --- | --- |
| KIR and C++ placement | The returning function consumes its first and third parameters. The throwing function consumes its sole parameter. Each receives its own C++ scope guard. |
| Release contract | Kenbi verified `@frees(payload)` on the generated release function, with its implementation present. |
| Native gate | Ownership, bounds and initialization covered 43 reported function-name entries. All 12 modeled memory functions were verified. |
| Static control | Removing `delete` from a checker-only copy of the release function produced `CONTRACT_NOT_HONORED` on the declared parameter. |
| C++ parity | Both programs printed `42` and exited with status 0. |
| Rejections | Twelve cases stopped `emit` and `run` before native compilation and preserved the previous artifact. |
| ASan and UBSan | Zero diagnostics at `-O0` and `-O2`. |
| Valgrind | Zero errors and zero bytes in use at exit for the frontend and for generated C++ at both optimization levels. The guarded and equivalent ordinary Box programs both made ten allocations and ten frees at `-O2`. |
| LeakSanitizer | The runtime reported a ptrace restriction and the standalone check was skipped. |

The static control was checked without native compilation or execution.
Reassigning or transferring a guarded Box is rejected by KIR validation.
The verification report includes a second heap summary from an equivalent
program. Its returning function uses `@moves` and its throwing function
constructs an ordinary local Box.

## Checker revision

The verified tool was a release build of Kenbi 0.1.3 at
`ff5e2d792ab2b99029ccba9829d556287c14ee56`, with SHA-256
`6ac5463e1bf89f7c24d955d8bb2399ed8952015dcef09b1bfa55e9fb17050ed6`.
The initial C++ frontend build checked all 219 translation units using
the previous revision `d9e8972`. The current checker passed all 219 final
frontend inputs before the changed source-error unit was recompiled and the
generated-program tests ran. The final check covered 709 reported
function-name entries with zero Red results. The environment was Linux
x86-64, Clang 14.0.0 and Valgrind 3.18.1.

See the [JSON results](kenbi-frees.json) for the release contract,
memory checks, input hashes and rejection cases.

```sh
python3 scripts/verify-kenbi-frees.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --report build/kenbi-frees.json
```
