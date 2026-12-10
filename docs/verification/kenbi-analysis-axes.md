# Required Kenbi analysis axes

Date: 2026-11-22. Profile: Linux x86_64, C++20, Clang and libstdc++.
The new requirements are `locks`, `taggedUnions` and `references`. Source
functions, source blocks, project settings and command options can request
them. KIR retains the requests, and the driver requires a clean report with
file-wide scope for every requested axis. Ownership, bounds and initialization
remain required on all compiling paths.

## Checker versions and capability probes

The committed baseline is Kenbi **0.1.3**, revision
`976432d3064360050e8a3bfca5d5b001327be9aa`. It supports the lock and tagged-union
axes. A release build from the same commit with reference-validity changes
in six checker source files also reports **0.1.3**. The tested source diff
from that commit has SHA256
`ce262062d7636cc09f6e7e1e85aacf77510acff495dc5fb2f789fb1233dd8200`.
Both binaries are identified independently in the [results](kenbi-analysis-axes.json).
The reference-capable build is a development snapshot.

The positive controls require `LOCK_LEAKED` for an unreleased POSIX mutex,
`TYPE_CONFUSION` for an unchecked tagged-union access, and `REF_INVALIDATED`
for use of a pointer into a vector after growth. Controls run only through
static analysis. The committed checker reports no reference axis and rejects
the command before publishing output. A test proxy removes the generated
file's lock scope after a successful real check, and both `emit` and `run`
reject it. The `-o` case preserves the previous artifact.

A separate baseline probe reported `LOCK_LEAKED` for
`pthread_mutex_lock(lock)` without an unlock. The same file's
`std::mutex::lock()` probe had file-wide lock scope but no corresponding
finding. The supported lock model depends on the checker and API in use.

Configured `--safety` was tested on equivalent scalar C and C++ functions
under a no-allocation profile. C returned `verified` and exit 0, and C++
returned `unverified` and exit 1. The current checker leaves implicit C++
construction, destruction and dispatch effects unsupported in that mode.
The configured mode is separate from the three optional axes described here.

## Pomeranian results

| Program | Extra required axes | Function entries | Result |
| --- | --- | ---: | --- |
| Imported function and annotated block | Locks, tagged unions | 21 | Matches C++, `42` |
| Fixed-array reduction | References | 22 | Matches C++, `42` |
| Owning array operations | References | 35 | Matches C++, `42` |

The owning array fixture reserves storage, moves owned values into a
collection, takes a snapshot, and removes values at both ends. The
[handwritten model](../../examples/koichiro-checks/owning-vector.cpp) uses
`std::vector<std::unique_ptr<...>>`. All three examples pass direct execution,
ASan/UBSan and full Valgrind. Full Valgrind reports zero errors and zero
remaining blocks. The owning example reports five allocations and five frees.
Source-imported function and block requirements survive KIR transport. The
project and command selections accumulate. A library header and relocatable
object also pass with the requested lock scope.

The changed C++ frontend passed its mandatory gate before compilation across
218 translation units and 697 reported function-name entries. A separate
check with the first reference-capable working snapshot also passed that
full frontend gate. Focused Go tests, the capability-report tests and vet pass.
The selected-command, native build/run, project, workflow and release smoke
regressions pass on the committed baseline, covering 82 native executions.
Together with the three new examples, the matrices cover 91 successful
native executions, 22 full-Valgrind checks and 22 ASan/UBSan checks.
Valgrind supplies the leak evidence for these runs.

## Reproduce the matrix

```sh
python3 scripts/verify-kenbi-axes.py \
  --driver build/pomec-kenbi-axes/pomec \
  --baseline-kenbi "<path-to-baseline-kenbi>" \
  --reference-kenbi "<path-to-reference-capable-kenbi>" \
  --report build/kenbi-analysis-axes.json
```

The retained development bundle contains Pomeranian's tools. Select the
appropriate Kenbi binary explicitly. See the
[annotation guide](../source-koichiro-annotations.md) for usage.

The standard regression reports cover [compiler commands](kenbi-axes-commands.json),
[workflow commands](kenbi-axes-workflow.json), [project files](kenbi-axes-project.json),
[native build and run](kenbi-axes-native-build.json), and the [release smoke
matrix](kenbi-axes-bootstrap.json).
