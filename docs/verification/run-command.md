# pomec run verification

Date: 2026-11-22. Compiler distribution version: **0.1.0-dev**.
The new `run` command builds, verifies and executes a private native executable,
then removes it. This record covers the initial Linux x86_64 hosted profile.

## CLI and lifecycle

`build` and `run` share native option registration, source generation and the
mandatory Kenbi-before-compilation gate. `run` reserves `--` for exact program
argument forwarding, inherits standard streams, environment and caller working
directory, and has no persistent output option or binary cache. The build and
execution deadlines are independent. Program execution defaults to no deadline.

Ordinary nonzero program statuses are propagated without an extra compiler
error line. Independently signaled programs use 128 + signal number. Tool/start
errors return 1, deadlines return 124 and interrupted requests return 130.
Temporary programs are removed after successful execution, nonzero exit,
failed builds and handled cancellation. Noninteractive streams permit an
isolated process group for deadline cancellation; character-device streams
retain foreground-job compatibility.

Go helper-process tests verify source/check/compiler/program ordering, exact
arguments (including spaces and shell-like literals), stdin/stdout/stderr,
working directory, normal status 7, failed frontend/checker/compiler paths,
pre-cancellation, execution deadlines and scratch cleanup. A descendant test
confirms that a noninteractive deadline also stops a spawned worker. These are
Go tool/process fixtures; no deliberately invalid native program is compiled or
executed. Parser tests confirm program flags after `--` cannot become compiler
options and that `-o` is rejected by `run`.

Focused Go regressions and vet pass; the capability-report selection passes in
**19.169 seconds**. The fast CI definition includes the new run packages. A first
hosted execution remains pending.

## Current Kenbi and frontend provenance

The selected checker is a fresh release build of committed revision
**976432d3064360050e8a3bfca5d5b001327be9aa**. Its new `@borrows`/`@unique`
parameter-retention checks were reviewed and enabled through normal checking;
no suppression or unsafe vouch was added.

The complete frontend gate and scope regression pass in **102.321 seconds**:
**218 translation units / 692 reported function-name entries**, all mandatory
ownership/bounds/initialization axes in file mode, zero findings/vouches.
Modeled frontend memory counts remain **0**, separately from file-wide scope.
The **397 frontend C++ source/header inputs** and retained frontend binary digest
match the prior checked build. The unchanged frontend is reused without another
C++ compilation. Every newly generated program receives a fresh pre-compilation
gate using the selected current checker.

The new I/O header explicitly opts into whole-file analysis with trailing
annotations. Both of its functions are checked on all three mandatory axes;
modeled memory counts are 0/0. The owning string-array header independently has
23 modeled/verified functions, and its generated caller has 6/6. Pure-source
examples have 0/0 modeled counts with affirmative file-wide scope.

## Public-command results

The [reproducible matrix](../../scripts/verify-native-build.py) now covers
**8 actual `pomec run` invocations** in addition to the native-build memory
matrix. Each result is checked against
[independently handwritten Go](../../examples/native-build/reference.go):

| Program | Run modes | stdout | Status |
| --- | --- | --- | ---: |
| Fixed-array sum | O0 / O2 | `42` | 0 |
| Source modules | O0 / O2 | `42` | 0 |
| Native owning string arrays | O0 / O2 | `42` | 0 |
| Native standard-input reader | O2, input `A` | `65` | 0 |
| Native normal exit | O2 | empty | 7 |

The reader also emits `character read` to stderr. The exit example uses normal
process termination without live user-owned resources; it is not a crash path.
All eight run scratch directories are empty afterward. Invalid source and a
missing checker are rejected with no program output or retained temporary
binary. Exact argument and working-directory transport are additionally checked
by the Go process fixtures; no new source-language argument-reading API is
claimed.

A separate pseudo-terminal invocation of the reader passes: input `A` followed
by newline produces `65` and returns status 0. The current generated-code gate
runs before compilation for that invocation as well. This verifies the terminal
stream path independently of piped/captured I/O.

## Memory and regression scope

The same three primary examples additionally pass **6 native builds and
18 executions**: native O0/O2, full Valgrind O0/O2 and separately gated
ASan/UBSan O0/O2. Together with the eight run invocations, the automated matrix
contains **26 native executions**. The pseudo-terminal check is separate.

All six full-Valgrind runs report **0 errors / 0 bytes / 0 blocks at exit**.
At each optimization level, each pure example has 2 allocations / 2 frees /
76,800 allocated bytes, and the owning example has 3 / 3 / 76,864. No ASan/UBSan
diagnostic occurs. ASan leak detection is disabled and LSan is not run by this
profile. The leak-check runs target compiled versions of the three primary
programs; they are not Valgrind instrumentation of the Go driver or the two new
I/O/exit examples.

Generated C++ hashes for the three primary examples match the preceding
[native-build record](native-build.json). The new command adds orchestration,
not new language semantics or a runtime wrapper inside generated programs.
Language completion inventories are unchanged. Machine-readable
[results](run-command.json) retain all outputs, statuses, scope and memory
summaries without private paths.

## Retained artifacts and fingerprints

The development driver/frontend pair is retained under `build/pomec-run/`.
This is a development build, not a newly approved distribution candidate.
Current compiler/support input inventory: **1279 files**, SHA256
`48727c1988f7480b45089c673fe8d49249cd61b134cde745e5051da6375dd92f`. The fingerprint hashes sorted relative paths, a NUL,
file bytes and another NUL over production `.go`, `.cpp`, `.hpp` files in
`frontend/cpp`, `internal`, `kir`, `tools`, plus module files. Tests and external
native headers/toolchain dependencies are outside that aggregate.

| Tool/artifact | SHA256 |
| --- | --- |
| pomec | `9df2a4a4086591199ab26a688290138326d31a4f500a57d8798509829aa6f995` |
| frontend | `48d2804c37d127318dbbe122718befb5185a5a50154bee47109b65b34a008d78` |
| kenbi | `adef9321eeb384e93e95e6294da7c5fcfd79d3af52331c12cff4f90dda5b7c03` |
| cxx | `31925065812631303cf9af9a30b2f56427d2102667a87a9fb4ba03a306104589` |
| go | `21350e85bd5155dbfc55f3156a92c7e7101839ee8ac66df4416fa029dcce5abc` |
| bindings | `2d380c83189177b0cdba8b0c035116ed50e5f43af195af966aff305873a2374a` |

These hashes establish selected input/artifact identity, not signed
attestation or arbitrary external-library safety. Native contracts retain their
reviewed assumptions. Use [running programs](../running-programs.md) for
invocation, deadline and cleanup rules. The [release checklist](../release-v0.1.md)
still applies; no publication or license selection is performed here.

## Temporary artifacts

After all verification processes completed, task-owned checker/dependency copies,
Go/Nim caches, native outputs and raw logs were removed: **3,353 files /
268 directories / 276,766,720 allocated bytes (263.95 MiB)**
across unique inodes, including directories. The retained development driver and
frontend remain under `build/pomec-run/`; earlier checked artifacts and unrelated
temporary files were preserved.
