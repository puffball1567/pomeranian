# Kenbi verification of returned native pointers

The fixture uses `@returns_into(input)` on two Pomeranian imports of
one C++ adapter. It selects the first and last elements of a fixed
integer array, then exercises a null result, a one-past result and an
empty array. The generated wrapper tests membership in the live array
before reading a value.

| Check | Result |
| --- | --- |
| KIR and C++ output | Both imports retained the native parameter name. The frozen definition contains one `@returns_into` and one `@counted_by` directive. |
| C++ parity | Both the generated executable and the handwritten C++ reference printed `42` and exited with status 0. |
| Native gate | Ownership, bounds, initialization and references were enabled across 35 reported function-name entries. All seven modeled memory functions were verified. |
| Rejections | Eight cases stopped both `emit` and `run` before the compiler was invoked. An existing output artifact was preserved. |
| ASan and UBSan | Clean at `-O0` and `-O2`. |
| Valgrind | Zero errors and zero bytes in use at exit at both optimization levels. |
| LeakSanitizer | The runtime reported a ptrace restriction and the standalone check was skipped. |

The static controls exercise an undeclared returned-pointer dependency, a
pointer to expired storage and an explicit allocation return. The other
rejections cover incorrect placement, repeated annotations, a wrong
parameter, an unannotated pointer-copy alias and a report missing
file-wide reference checks. Rejected inputs were never compiled or run.

## Checker revision

The verified tool was Kenbi 0.1.3 at
`3f45850624e8407a42bdfa59a53bb874323cc543`, with SHA-256
`83d60deb5398583e11eaaad967035f258b840c35c4726dd7bef022f7b8cfe7f4`.
The checker covered all 219 C++ frontend translation units before
compilation, with 707 reported function-name entries and zero Red results.
The environment was Linux x86-64, Clang 14.0.0 and Valgrind 3.18.1.

The counted-import, exclusive-import, source-comment, reference-contract,
compiler-command and workflow regressions passed. The
[JSON results](kenbi-returns-into.json) list the exact fixture hashes, tool
identities, diagnostics and memory checks.

The broader KIR suite reached its 10-minute timeout. An isolated rerun
passed `TestValuePathForeignDifferential`, which was running at the
deadline. `TestCallbackStorageExecutionAndIdentity` and
`TestNestedMapStorageDepth` also failed when run independently.
Coverage from those two tests showed no execution of the returned-pointer
implementation.

```sh
python3 scripts/verify-kenbi-returns-into.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --report build/kenbi-returns-into.json
```
