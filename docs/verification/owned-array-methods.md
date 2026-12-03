# Owner-array methods and ordered mutation preparation

Run date: 2026-11-15. [API contracts](../cpp-owned-arrays.md#basic-mutating-methods).

Hakuryu owner arrays expose thirteen basic methods: `write`, `replace`, `push`,
`insert`, `pop`, `shift`, `removeAt`, `reserve`, `capacity`, `swap`, `move`,
`clear` and `truncate`. Each lowers to the same existing KIR operation as its
explicit `arrayBox` builtin. The frontend adds no runtime adapter. Capacity is
read-only; other receivers are mutably borrowed. Insertions and replacements
consume their incoming Boxes, including rejected positions. Removal returns
an independent checked payload, with automatic cleanup of the original Box.

Core mutations now validate their actual emitted preparation order: receiver,
then operands, then mutation. Completed independent factory borrows end between
stages. Stable receivers stay protected while scalar/index/owner inputs are
prepared; payload snapshots can read them, while nested mutation or consumption
is rejected. A receiver factory's transfers invalidate later operand reads.
Live storage views and enclosing-call alias checks remain enforced.

Visible declared extensions retain their ordinary precedence and error
behavior. Nonowner arrays retain their existing contracts, including the
independent `{ok, value, rest}` result of value-array extraction. These methods
are not a JavaScript Array compatibility claim.

## Workloads

| Test group | Scope |
| --- | --- |
| `TestCPPFrontendOwnedArrayMethods` | 512 rows × 12 payload families = 6,144 cases; four lengths, 17 payload observations and a sixteen-bit operation/capacity mask per case |
| `TestCPPFrontendOwnedArrayMethodsCanonicalIR` | Byte-identical canonical KIR for all thirteen methods and explicit builtin forms across twelve payload families |
| `TestCPPFrontendOwnedArrayMethodsShapes` | Thirteen executable graphs: twelve compositions plus a two-file export/import graph |
| `TestCPPFrontendOwnedArrayMethodsRejections` | Fourteen invalid programs: six downstream ownership violations and eight frontend argument/type/extension errors |
| `TestCPPFrontendOwnedArrayMethodsAllocations` | 128 complete integer-owner lifecycles, exact allocation/release counts, retained capacity and identity checks |
| `TestCPPFrontendOwnedArrayMethodsCompilerMemory` | 30 compiler inputs: sixteen valid programs, six downstream ownership-invalid programs and eight frontend-invalid programs |
| `TestOwnedArrayCoreOperandStaging` | Finished factory borrows, consume-before-read rejection, scalar snapshots, nested mutation rejection, and const/live-view rejection for twelve core mutators |

The handwritten Go model uses ordinary pointer slices, direct payload writes,
replacement, append, slice insertion/removal and independent pointer permutation.
It shares no KIR emission helper or generated C++ algorithm. Cases cover eight
integer widths, booleans, binary32/64 representations, owning strings with NUL
and UTF-8, empty through five-element inputs, signed extreme positions and
out-of-range positions. Capacity is reserved only to a small finite value;
negative reserve requests are checked without attempting huge allocations.

Executable compositions exercise read-modify-write snapshots, receiver/index/
payload and receiver/index/incoming-owner factories recording order `1,2,3`,
declared extension precedence, named/temporary record fields, loop-local owners,
mixed fixed-width integer index types, source modules, signed zero and NaN bits,
ordinary value-array extraction, and contextual int8/float32 Box literals in
push/insert. Literal payloads receive the destination type; out-of-range integer
literals are rejected. Invalid programs include a receiver
factory consuming an owner before a later payload read, mutation of a held
receiver during index preparation, use after failed consuming insertion,
const mutation, moved receivers and unsupported saved builtin methods.

The allocation probe reserves capacity before measuring. Prepared push/insert,
integer payload writes and handle swaps/moves allocate nothing. Incoming Box
identities transfer intact; writes preserve identity, while replacement changes
it and releases the replaced owner exactly once. Removal/pop/shift release one
Box each. Failed insertion consumes and releases its incoming Box. Truncation
and clear release exactly their removed owners, and empty operations retain
capacity. Every lifecycle balances all allocations and releases.

Counter assertions run under Clang O0/O2 UBSan, GCC O2 UBSan and Clang ASan/UBSan.
Valgrind interposes global new/delete, so its independent run retains all value,
identity, capacity and full memory/leak assertions without claiming custom
counter measurements. Both variants have separate Kenbi gates before compilation.

## Validation results

Times below are test-group wall times, including native compilation where
applicable; they are not target-runtime benchmarks.

The final checker snapshot passed the **6,144-case handwritten-Go comparison**
under Clang O0/O2 UBSan, GCC O2 UBSan, Clang ASan/UBSan and full Valgrind
(78.11s). Each working configuration checked **24,576 lengths**, **104,448 payload
observations** and **6,144 operation/capacity masks**. Method and explicit builtin
forms produced byte-identical canonical KIR across all twelve families (0.62s).

All **thirteen executable graphs** passed Clang O0/O2 UBSan, ASan/UBSan and
full Valgrind (92.51s). All **fourteen invalid programs** were rejected at the
intended frontend or downstream ownership stage (0.03s).

The **128-lifecycle allocation probe** passed all four counter configurations
and independent full Valgrind (13.69s). Prepared mutation adds no allocation,
owner identities transfer or persist as specified, removed/replaced/rejected
owners are released exactly once, and complete scope cleanup balances.

The final **seven-group source batch** passed in **761.652s**. Its existing
`TestCPPFrontendOwnedArrays` regression also passed all 512 input pairs × twelve
payload families (**6,144 additional cases**, twelve payload observations and
one operation mask each) under the five working native configurations (46.19s).

The compiler-memory group passed all **30 inputs** under ASan/UBSan and full
Valgrind (393.09s, including the instrumented frontend build). Successful KIR
and rejected-program diagnostics matched the ordinary frontend exactly. Sixteen
programs are valid, six produce frontend KIR rejected by downstream ownership
checks, and eight are rejected directly by the frontend.

All **38 selected KIR contract/ownership groups** passed with the final staging
fixtures (0.229s). Four selected native insertion/layout/callback/sort regression
groups passed (67.537s), including GCC O0/O2, Clang O2, ASan, UBSan and Valgrind.
Those earlier native regressions used the same release's prior source manifest
`d8757fbf5848e0b8794fd8e2c0e8cbc1e5ff77db0c9c730bc0228b648352db58`;
the final source matrix uses the checker manifest recorded below.

Complete frontend gates cover **195 translation units / 618 reported
function-name entries**, with ownership, bounds and initialization explicitly
file-wide for every unit, zero findings and zero unsafe vouches. Static positive
controls detect double-free, unvalidated indexing and uninitialized reads
without executing invalid programs. Generated programs have separate gates
before compilation. Legacy `memoryFunctions` / `verified` counters remain zero;
affirmative scope metadata and controls establish the enabled analyses. No
finding suppression or reduced mandatory analysis axis is used.

The CLI example returned `42` under Clang O2 ASan/UBSan, UBSan alone and an
ordinary non-PIE build. Its own three-axis gate covers **35 function-name
entries**. Full Valgrind reported **zero errors, 5 allocations / 5 frees and
zero bytes / blocks at exit**. The corrected frontend emits byte-identical
example C++, permitting reuse of those exact checked binary inputs.

Source compiler/CLI, Hakuryu CLI and coverage-report tests passed, with both
progress documents regenerated. Production `go vet` passed for KIR and those
packages. These are targeted results, not a claim that every repository test ran.

LSan positive controls identify an unsupported ptrace environment. These skips
provide **no leak-free evidence**. Full Valgrind supplies working leak checks;
ASan uses `detect_leaks=0` independently of its other checks.

## Complexity and limits

Method spelling adds no target runtime layer or allocation. Operation costs
remain those of the existing vector/Box implementations: indexed write/swap are
constant handle work, ordered insertion/removal/move may shift handles, and
clear/truncate destroy their selected owners. Reserved insertion avoids vector
growth. Explicitly returned string payloads retain ordinary copy costs. This
hosted profile does not claim bounded heap latency or heap-exhaustion recovery.

## Reproduction

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendOwnedArrayMethods' -count=1 -timeout=35m
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./kir \
  -run '^TestOwnedArrayCoreOperandStaging$' -count=1
```

Compiler tests gate the complete frontend before building it. Generated
programs receive their own checks before native compilation. Static negative
controls are analyzed without executing invalid programs. Compiler-memory
validation compares successful KIR output and rejected-program diagnostics with
the ordinary frontend baseline under ASan/UBSan and full Valgrind.

## Progress accounting

The original 48-goal source catalog remains **2 complete / 46 partial / 0 pending**
(**4.2% complete**, **100% first-use reach**). The selected native C++ catalog
remains **6 complete / 22 partial / 9 pending** out of 37; all eighteen managed API
goals remain partial. This batch expands usable method syntax and the ownership
preparation model within existing partial scopes. It does not imply full C++
coverage or whole-language completion. The twenty-name standard bare owner-array
free-function inventory remains unchanged by these method connections.

## Source provenance

Kenbi was freshly built from the current working-tree source based on release
commit `7102b3891caad5124bdcf47b239c021073dceea3`. Its 22-file source manifest
hashes to `038c3d0b79ac8812a6afe08b63af538d51a4d1f008ea6dce16e132159bcdbe29`.
The eight-file checksums dependency manifest hashes to
`4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53`.

Manifest SHA-256 values (UTF-8 JSON mapping relative filenames to file SHA-256,
sorted keys, two-space indentation, no trailing newline):

| Inventory | Files | Manifest SHA-256 |
| --- | ---: | --- |
| Frontend `.cpp` / `.hpp` | 353 | `106c2e541dcb6135856f0cf5682e00d635b340f9887698beaee49abb96aa5393` |
| Flat production KIR `.go`, excluding tests | 274 | `51eb92333d380f4a74e3f97326b40a113650548ffe7a125ab7548fcc4949b92f` |

The normal frontend snapshot binary hashes to
`e160fcf17d87a5f269220bf03210718f34e8ab0e3cdffc961ba1c71ae1204427`.
Reuse verifies complete source, compiler/flags and binary fingerprints. The
instrumented frontend is built separately for the compiler-memory workload.
Toolchain: Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and Valgrind 3.18.1 on Linux amd64.

## Temporary-file cleanup

After every checker, compiler and test process finished, the exact task-owned
temporary root was removed, including checker snapshots, dependency copies,
Nim caches, Go caches, frontend snapshots, instrumented objects, native test
binaries and raw logs. Removed allocated storage: **569.7 MiB** (unique
inodes). Unrelated temporary files were left untouched.
