# Source namespace declaration verification

Date: 2026-11-19.

Later [nested namespace](nested-namespaces.md) and
[static alias](namespace-aliases.md) increments extend this initial profile.
The evidence and initial limits below retain their recorded source snapshot.

The [source namespace profile](../cpp-namespace-declarations.md) adds top-level
named function scopes, reopening, qualified calls and lexical member lookup.
It lowers to ordinary KIR functions rather than introducing runtime namespace
objects, allocation or reference counting. This report covers that initial
usable profile; it does not claim complete C++ namespace compatibility.

## Behavioral evidence

The primary fixture compares **512 input pairs × 15 complete values and
comparison flags = 7,680 observations per mode** against handwritten Go.
It covers same-spelled functions in distinct scopes, unqualified member calls,
qualified cross-scope calls, reopening, exact overload composition, generics,
default callbacks, immutable captures, local/parameter shadowing, root fallback,
bounded recursion and automatic Box replacement. KIR transport is canonical
after encode/decode, retains inferred borrowing, and contains no namespace
parser markers or declaration-context metadata.

An independent handwritten C++ implementation uses actual C++ namespaces and
`std::unique_ptr` replacement. **1,024 evaluations × 15 observations = 15,360
complete values and comparison flags** match both generated C++ and the Go
model; the independently calculated checksum is **11431173226976959363**.
Clang O0/O2, GCC, ASan/UBSan and full Valgrind all pass the final reference test.
An earlier reference fixture triggered Clang's unused-lambda-capture warning;
using an explicit init-capture corrected the fixture without disabling warnings.
The corrected reference was rerun successfully against the final frontend.

Nine additional composition programs return **42** in those five native modes:
exact integer overloads, structural records, fixed arrays, empty scopes and
generic function values, scalar defaults, an outer type alias sharing a member
name, builtin-expression shadowing, outer constant shadowing and a member
sharing its namespace's name. These check that namespace lookup does not
silently turn a call into a type cast, constant or builtin expression.

The public CLI example returns **42** in the five native modes. A separate
nonallocating freestanding program compares **203 signed inputs** against Go
under Clang O0/O2, ASan/UBSan and Valgrind. Its core object has no undefined
symbols or writable static storage. This is execution/object evidence, not a
hardware, stack-depth or worst-case execution-time proof.

Three source modules independently declare the same private namespace/member
names. Root export wrappers compose with namespace imports and separate native
library/client translation units. **512 inputs × 2 full values = 1,024
observations per mode** pass Clang O0/O2, ASan/UBSan and Valgrind. The C++ client
uses both public C++ and selected scalar C ABI headers; generated public
headers expose no private namespace function identities. This is not a new
standalone C-language client test.

## Diagnostics and compiler memory

Twenty-four single-file programs reject unsupported declarations, unknown or
unqualified members, namespace/value collisions, duplicate definitions,
invalid generic arity, computed namespace access, malformed input and incorrect
constant-array-extent lookup. Two of these use 257-byte identifiers to check the
256-byte namespace/member name bounds without exhausting resources. A separate
two-file case rejects an import namespace collision. Rejections produce normal
compiler diagnostics and no generated C++; invalid programs are not executed.

The compiler-memory group runs **26 module graphs: 2 accepted and 24 rejected**.
The final instrumented frontend and full Valgrind preserve ordinary frontend
output and diagnostics byte-for-byte across all 26 graphs. The group passes
in **438.10s**, including construction of the instrumented frontend. No
sanitizer or Memcheck error is reported. No intentional native crash, resource
exhaustion or signal-producing runtime test is introduced.

## Static gate and runtime memory checks

A freshly rebuilt, unmodified Kenbi release executable checks **210 frontend
translation units / 661 reported function-name entries** before native
compilation. Ownership, bounds and initialization are file-wide on every unit;
there are no findings or unsafe vouches. Static positive controls remain active.
The frontend reports **0 modeled memory functions / 0 verified**; these counters
are not a count of all operations checked by the three file-wide axes. Optional
lock and tagged-union axes are not enabled for this increment.

A subsequent fresh release build includes Kenbi's call-site checks for
parameter-to-parameter invariants. It also passes the complete 210-unit static
gate and its positive controls. The final handwritten-reference matrix and
namespace rejection group pass with that checker in **112.018s** overall;
the public generated example also passes its direct check. No checker rule or
source was patched to obtain these results.

The generated public example separately passes direct Kenbi checks on **22
reported function-name entries**, with all three axes file-wide, no findings,
no vouches and zero modeled memory functions. Clang O2, ASan/UBSan and full
Valgrind return **42**. Memcheck reports **0 errors**, **0 bytes / 0 blocks**
at exit, **2 allocations / 2 frees**, and **76,800 total allocated bytes**.
These include runtime/library activity, not namespace adapter allocations.

ASan uses `detect_leaks=0`; UBSan halts on errors. Sanitized executables use
non-PIE and DWARF4. Valgrind checks all leak kinds with error exit code 99.
LSan's independent runtime control reports ptrace incompatibility and those
groups skip; no LSan leak-free credit is claimed. This increment adds no
concurrency workload and claims no new native TSan result.

## Regression and progress accounting

The eight new namespace groups have focused execution coverage. Six existing
groups also pass: namespace exports, namespace imports, class operators,
class differential execution, function overload differential execution and
freestanding value-method overloads. The regression batch ran before the final
identifier-length guard; the final namespace matrix and compiler-memory group
include that guard. Results are recorded across focused runs, not as a claim
that an earlier batch containing the reference-fixture warning passed whole.

Capability-report, source compiler, source CLI and public CLI Go package checks
pass. Relevant Go vet checks pass. A whole-repository regression was not run.

The selected correspondence inventory remains **37 low-level rows / 18
high-level rows**. Namespaces advance from pending to usable partial support:
**6 supported / 24 partial / 7 pending**, or **30/37 usable rows (81.1%)**,
previously **29/37 (78.4%)**. Fully supported low-level rows remain **6/37**.
High-level rows remain **0 supported / 18 partial**. The separate mixed source
plan remains **2 supported / 46 partial / 0 pending**, with **48/48** usable goals.
These fixed row inventories are not API-size-weighted or overall completion.

Correspondence catalog version **4** preserves row IDs and acceptance goals,
replaces the namespace spelling placeholder, and retains the version-3 baseline.
Its fingerprint is
`9615a75627c80e91a26197e4e072108c64ea14150e5af5c2135976088682e0e5`.

## Reproduction

```sh
KIR_KENBI=<path-to-fresh-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNamespace(Declarations|Compositions|Reference|Rejections|CLI|Freestanding|Library|CompilerMemory)$' \
  -count=1 -v -timeout=40m
go test -buildvcs=false ./tools/coverage-report ./internal/sourcecompiler \
  ./internal/sourcecli ./tools/hakuryu
```

Run the existing Kenbi static gate before compiling native code; do not replace
the checker with a stub or suppress an axis to obtain a passing result.

## Source provenance

The final ordinary frontend snapshot matches all **383** current frontend
inventory entries. Inventory digests hash sorted project-relative UTF-8 paths,
a NUL, file bytes and another NUL. The test inventory counts source files,
not tests executed. Checker sources remain unmodified.

| Inventory/artifact | Files | SHA256 |
| --- | ---: | --- |
| Frontend | 383 | `6a9b89c609e83154ccbdd415132d6129270843dbcff05235a790e2eb9e2739b8` |
| KIR production Go | 304 | `cfcea146d8c81f4710b7ec0407e5a46d6710329248c9c0982fd77448c2482a30` |
| C++ binding production Go | 20 | `1866018126d5f2da1b92a8b9385d260a0c9fe82c15cf5db2cd50e956bf88dc56` |
| Native frontend Go test sources | 1,558 | `2463ca4c2a6f7107ada4f5f85fc4e2686564c508f3ca79a7e0a664590d7756ef` |
| Namespace tests and public example | 7 | `a9a8a10ae0e59f362d2c93c583ae9232f11601830ffc70199eaeb6fc8dca7669` |
| Initial unmodified checker snapshot | 22 | `2719bcb20863a0dd7f92213f81bc2487d91747ce665b96d9576149bff9abbd0a` |
| Final unmodified checker snapshot | 22 | `e6760b48491aa3f27c43d56dd4594f622d9a5dd26aa6b2708f34a4ce2645e000` |
| Checksums dependency source | 7 | `a08cb0c33189f635f642999fcae974fd20b8bd437b4ee8ec15919c71926d5804` |
| Initial checker release executable | — | `bc9b6438c3ff518f71e2d12755332cdeaeca11bdad5b1b7fd1f20fb71447fa29` |
| Final checker release executable | — | `4830e4c56180fa90b0f0a450e939368af9b7319f8378a243460bab3cbfee47d2` |
| Ordinary frontend executable | — | `b0fdadedffa59f141f398156c5ac75d92feef5b77d1aaa47a99510f128aaa4de` |

Tools: Linux x86_64, Nim **2.2.10**, Clang **14.0.0**, GCC **11.4.0**,
Go **1.26.10**, Valgrind **3.18.1**. No cross-platform execution claim is made.

## Remaining scope

Nested/anonymous/inline namespaces, namespace-local types/constants/classes or
imports, using declarations, namespace aliases/exports, extension methods and
literal public native namespace ABI remain outside this first profile. Source
module namespace scopes remain independent; root export wrappers provide the
currently tested boundary. General C++ source ingestion and TypeScript runtime
namespace compatibility are not implied.

## Temporary artifacts

After verification, the task-owned temporary tree was removed: **3,431 files,
276 directories, 604,598,272 allocated bytes** (576.6 MiB),
counting each `(device, inode)` once and including directory blocks. Logical
file bytes were **591,556,189**. This removed copied checker sources, Go/Nim
caches, ordinary/instrumented compiler snapshots, generated probes, executables
and raw logs. Only this task's temporary tree was deleted; reproducible tests,
source fingerprints and the recorded results remain in the repository.
