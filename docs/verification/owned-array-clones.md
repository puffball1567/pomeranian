# Explicit owner copies and value snapshots

Run date: 2026-11-14. [API contracts](../cpp-owned-arrays.md#explicit-owner-copies-and-value-snapshots).

Hakuryu `clone`, `cloneRange` and `toValues`, including explicit
`arrayBoxClone`, `arrayBoxCloneRange` and `arrayBoxToValues` builtins, lower
through validated KIR into C++. Each read-only borrows the original owner array.
Box copies create independent owner identities; value snapshots have no link
back to the source. Assignment and ordinary calls retain move/borrow semantics.
All result cleanup is automatic.

`cloneRange` uses clipped half-open `int64` positions, including negative offsets
and omitted end. Source and endpoints are staged once in source order. Preparing
an endpoint cannot mutate or consume a held source. Independent receiver
factories finish before later endpoint factories; consumption still invalidates
subsequent reads. Enclosing calls retain ordinary alias constraints.

## Workloads

| Test group | Scope |
| --- | --- |
| `TestCPPFrontendOwnedArrayClones` | 512 input rows × 12 payload families = 6,144 cases; four lengths, twenty payload observations and capacity/write flags per case |
| `TestCPPFrontendOwnedArrayClonesCanonicalIR` | Byte-identical canonical KIR for methods and explicit builtins across all twelve families |
| `TestCPPFrontendOwnedArrayClonesShapes` | Thirteen executable graphs: twelve compositions plus a two-file export/import graph |
| `TestCPPFrontendOwnedArrayClonesRejections` | Ten invalid programs: three downstream ownership violations and seven frontend argument/type errors |
| `TestCPPFrontendOwnedArrayClonesAllocations` | 128 integer/long-string lifecycles, exact allocation counts, independent identities, unchanged source capacity and balanced cleanup |
| `TestCPPFrontendOwnedArrayClonesCompilerMemory` | 26 compiler inputs: sixteen valid programs, three downstream ownership-invalid programs and seven frontend-invalid programs |
| `TestOwnedArrayCloneContracts` | Three operations × twelve payload types, canonical transport, read-only inference and malformed KIR rejection |
| `TestOwnedArrayCloneStaging` / `TestOwnedArrayCloneFactoryStaging` | Const borrowing, held-source mutation rejection, completed factory borrows, consume-before-read rejection and enclosing-call alias preservation |

The independent handwritten Go model copies ordinary slices and mutates source,
copy and range results after copying. It shares no generated C++ loop. Payloads
include eight integer widths, booleans, binary32/64 bit representations and
owning strings containing NUL and UTF-8. Separate executable cases check signed
zero and NaN payload bits, empty arrays, omitted range end, loop-local copies,
conditional owners, self-rebinding, temporary and named record fields, direct
result arguments, module imports and independent string mutations. A receiver
factory and two endpoint factories record the exact order `1,2,3`.

The native allocation harness runs 128 complete lifecycles. A three-element
integer clone requires four allocations (one vector, three owners); a two-element
range clone requires three. A three-element value snapshot requires one buffer.
Empty ranges allocate nothing. A one-element long-string clone requires three
allocations (buffer, owner, character storage); its value snapshot requires two.
Original and cloned owners have distinct identities, and changing either leaves
other copies intact. Per-lifecycle allocation/release totals must balance.

Exact counters run under Clang O0/O2 UBSan, GCC O2 UBSan and Clang ASan/UBSan.
Valgrind interposes global new/delete, so its independent run retains value,
identity, capacity and full leak checks without asserting custom-counter costs.
Both variants receive separate Kenbi gates before C++ compilation.

## Validation results

The twelve-family handwritten-Go comparison passed all **6,144 cases** under
Clang O0/O2 UBSan, GCC O2 UBSan, Clang ASan/UBSan and full Valgrind (44.10s).
Every working configuration checked **24,576 length observations**, **122,880
payload observations** and source flags. Method and explicit builtin forms
produced byte-identical canonical KIR (0.23s).

All **thirteen executable source graphs** passed Clang O0/O2 UBSan, ASan/UBSan
and full Valgrind (75.55s). All **ten invalid programs** were rejected at their
intended frontend or downstream ownership stage (0.02s).

The **128-lifecycle allocation probe** passed all four counter configurations
and the independent full-Valgrind run (10.75s), including integer/string owner
independence and balanced automatic cleanup. The selected **23 KIR regression
groups** passed in 90.739s, including native comparison, range, segment, predicate
partition and splice checks. The three final clone-specific contract/staging
groups passed in 0.014s.

The final six-group source batch passed in **525.290 seconds**. Its compiler-
memory group passed all **26 inputs** under ASan/UBSan and full Valgrind
(291.32s, including the instrumented compiler build), matching ordinary-frontend
KIR or error diagnostics exactly. Sixteen inputs are valid programs, three
produce frontend KIR rejected by downstream ownership checks, and seven are
rejected directly by the frontend.

Complete frontend gates cover **194 translation units / 617 reported
function-name entries**, with ownership, bounds and initialization explicitly
file-wide for every unit, zero findings and zero unsafe vouches. Static positive
controls detect double-free, unvalidated indexing and uninitialized reads
without executing invalid programs. Generated programs have separate gates
before compilation. Legacy `memoryFunctions` / `verified` counters remain zero;
affirmative scope metadata and controls establish the active checks. No finding
suppression or reduced mandatory analysis axis is used.

The CLI example passed its own three-axis gate over **35 function-name entries**
and returned `42` under Clang O2 ASan/UBSan, UBSan alone and an ordinary non-PIE
build. Full Valgrind reported **zero errors, 11 allocations / 11 frees and zero
bytes / blocks at exit**.

Source compiler/CLI and Hakuryu CLI tests passed. Coverage-report tests passed
after regenerating both progress documents; production `go vet` passed for KIR
and these packages. These are targeted results, not a claim that the entire
repository test suite ran.

LSan positive controls identify an unsupported ptrace environment. Such skips
provide **no leak-free evidence**. Full Valgrind supplies working leak checks;
ASan uses `detect_leaks=0` independently of its other checks.

## Complexity and limits

Each operation takes O(selected length) work and output storage. Nonempty results
reserve one vector buffer; Box results additionally allocate one owner per
selected payload. Owning strings have ordinary explicit-copy costs. Empty results
allocate no output storage. The source retains its length, capacity and owner
identities. These APIs require hosted memory and do not claim bounded allocation
latency or heap-exhaustion recovery.

## Reproduction

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendOwnedArrayClones' -count=1 -timeout=35m
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./kir \
  -run '^TestOwnedArrayClone' -count=1
```

Compiler tests gate the complete current frontend before building it. Generated
programs receive their own checks before native compilation. Static negative
controls are analyzed without executing invalid code. Memory validation compares
accepted compiler output and rejected-program diagnostics with the ordinary
frontend baseline under ASan/UBSan and full Valgrind.

## Progress accounting

The original 48-goal source catalog remains **2 complete / 46 partial / 0 pending**
(**4.2% complete**, **100% first-use reach**). The selected native C++ catalog
remains **6 complete / 22 partial / 9 pending** out of 37; all 18 managed API goals
remain partial. These explicit-copy additions extend existing partial scopes.
They do not imply full C++ coverage, full language completion or NPM compatibility.
The standard bare free-function owner-array inventory remains twenty names;
these methods and prefixed builtins do not inflate that separate inventory.

## Toolchain and source provenance

The checker was rebuilt from the current Kenbi working tree based on release
commit `7102b3891caad5124bdcf47b239c021073dceea3`, including its seven modified
source files. The checked source was compared with the live working tree; an
unrelated installed binary was not used. The 22-file checker manifest hashes to
`d8757fbf5848e0b8794fd8e2c0e8cbc1e5ff77db0c9c730bc0228b648352db58`.
The checksums dependency manifest hashes to
`4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53`.

Canonical manifest SHA-256 values (UTF-8 JSON, relative paths mapped to file
SHA-256 values, sorted keys, two-space indentation, no trailing newline):

| Inventory | Files | Manifest SHA-256 |
| --- | ---: | --- |
| Frontend `.cpp` / `.hpp` | 351 | `966fbb93fe13d4e02441435bfb4ef86f7cb27d0c92e8430ff333df74876f798a` |
| Flat production KIR `.go`, excluding tests | 273 | `3a7b22041de1a6d54d7c13bad61065254fa688bfd71ef542587a1a9d69916127` |

The normal frontend snapshot binary hashes to
`97c2b9578477a5674660b54c33099358eeabe57080156b5840d1dfbd492ff9e4`.
Reuse checks complete source, compiler/flags and binary fingerprints. The
instrumented compiler is built separately for the compiler-memory workload.
Toolchain: Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and Valgrind 3.18.1 on Linux amd64.

## Temporary-file cleanup

After every compiler, checker and test process completed, this workload's exact
temporary root and its task-owned marker were removed, including binaries,
compiler snapshots, instrumented objects, checker/dependency copies, raw logs,
Nim caches and Go caches. Removed allocated storage: **441.2 MiB**. Unrelated
temporary files were left untouched.
