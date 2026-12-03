# Typed native enum bit flags

Run date: 2026-11-15. [API contracts](../cpp-native-enums.md#typed-bit-flags).

Hakuryu connects seven explicit scoped-C++-enum bit APIs through source checking,
validated KIR and C++ emission: `enumOr`, `enumAnd`, `enumXor`, `enumNot`,
`enumWithout`, `enumHasAll` and `enumHasAny`. Binary operands require the same
nominal enum identity. Bit-producing operations preserve that type; membership
queries return booleans. Zero masks satisfy `enumHasAll` and never satisfy
`enumHasAny`.

The lowering snapshots each operand once in source order, operates on unsigned
underlying bits and reconstructs the exact fixed-width representation. Signed
high bits are preserved without signed arithmetic overflow. Header-defined
bitwise operators are not invoked. Finished operand borrows end between stages;
consume-before-read and enclosing-expression alias checks remain enforced.
The existing native profile, comparison guards and public ABI restrictions stay
in effect. Source enum declarations remain future work.

## Workloads

| Group | Scope |
| --- | --- |
| `TestCPPFrontendNativeEnumFlags` | 768 rows × eight fixed underlying types = 6,144 cases, thirteen observations each |
| `TestCPPFrontendNativeEnumFlagsTransport` | Canonical KIR encode/decode/encode equality for the eight-type matrix |
| `TestCPPFrontendNativeEnumFlagsOperators` | Four deliberately non-equivalent native `operator|`, `operator&`, `operator^`, `operator~` implementations; results and a side-effect counter verify they are never invoked |
| `TestCPPFrontendNativeEnumFlagsShapes` | Fifteen executable graphs: fourteen compositions plus a two-file export/import graph |
| `TestCPPFrontendNativeEnumFlagsRejections` | Twelve invalid programs: ten frontend type/arity/shadow errors and two downstream ownership violations |
| `TestCPPFrontendNativeEnumFlagsCompilerMemory` | 29 compiler graphs: seventeen valid, two downstream ownership-invalid and ten frontend-invalid programs |
| `TestCPPFrontendNativeEnumFlagsAllocations` | 128 iterations × eight profiles, thirteen observed values each, volatile input staging, independent Go checksum and zero-allocation assertions |
| `TestNativeEnumFlagContracts` | Seven operations × eight underlying types, canonical transport and malformed metadata/arity/result/type rejection |
| `TestNativeEnumFlagStaging` | Repeated mutable context factories in separate stages; consumption order and enclosing alias rejection |

The handwritten Go oracle directly uses typed integer `|`, `&`, `^`, complement
and `&^`, independently of generated C++ casts or helpers. It checks all seven
APIs, zero-mask rules, mask clearing, XOR reconstruction and double complement.
The 768 input rows comprise 512 existing deterministic seed pairs plus the full
16 × 16 matrix of selected zero/one, sign/high-bit, boundary, all-bit and
alternating-bit patterns. Rows are executed cases, not a claim of unique inputs
or exhaustive enumeration of every integer pair.

Source compositions include signed int8 high bits, fixed/dynamic value storage,
copy-value callback captures, enum map keys, record updates, switch cases,
constrained generic copies, saved functions, source modules, discarded flag
calls and mutable-Box/native effect factories. Every binary effect fixture
observes `1,2` order; unary complement observes exactly one call. Invalid programs
also exercise consuming a context before the next operand reads it and accessing
that context in an unstaged enclosing sibling expression.

The allocation workload reduces all **13,312 observed values** into handwritten
Go checksum **18251522671818115840**, with ordinary unsigned hash arithmetic.
Volatile input staging and observed output retain a real workload under
optimization. Clang O0/O2 UBSan, GCC O2 UBSan and Clang ASan/UBSan require no
allocation or release during evaluation. Valgrind interposes new/delete, so its
independent variant retains the exact workload/checksum and full leak checks
without claiming custom-counter measurements. Both variants receive fresh
three-axis Kenbi checks before compilation.

## Validation results

The initial **six-group source batch** passed in **481.597s**. The **6,144-case Go
comparison** passed Clang O0/O2 UBSan, GCC O2 UBSan, Clang ASan/UBSan and full
Valgrind (9.41s), checking **79,872 observations per working configuration**.
Canonical transport passed (0.05s). The native-operator isolation probe passed
all five working configurations (9.92s).

All **fifteen executable graphs** passed Clang O0/O2 UBSan, ASan/UBSan and full
Valgrind (65.29s). All **twelve invalid programs** were rejected at their intended
stage (0.03s). The compiler-memory group passed **all 29 graphs** under
ASan/UBSan and full Valgrind (296.42s, including the instrumented compiler build),
matching ordinary-frontend KIR or error diagnostics byte for byte.

The permanent allocation test passed separately in **8.77s** (138.204s for its
fresh complete frontend gate and targeted package run). All four strict-counter
configurations reported zero evaluation allocations/releases and the independent
Valgrind variant matched the same Go checksum without memory errors.

The CLI example returned `42` under Clang O2 ASan/UBSan, UBSan alone and a plain
non-PIE build, after its own three-axis Kenbi gate over **30 function-name
entries**. Full Valgrind reported **zero errors, 2 allocations / 2 frees and zero
bytes / blocks at exit**.

All **fourteen selected KIR enum groups** passed (1.126s), including container,
callback, ordering, map-key, switch, representation, header and new flag checks.
The container test now distinguishes admitted move-only scalar-Box arrays from
copyable value arrays; capability-containing value containers remain rejected.
The existing native-enum source regression also passed its **64 × 179 observation
matrix** under the five working configurations (379.823s including a fresh
complete frontend gate and normal compiler build).

Complete frontend gates cover **196 translation units / 621 reported
function-name entries**, with ownership, bounds and initialization explicitly
file-wide for every unit, zero findings and zero unsafe vouches. Static positive
controls detect double-free, unvalidated indexing and uninitialized reads
without executing invalid programs. Generated programs have separate gates
before compilation. Legacy `memoryFunctions` / `verified` counters are zero;
affirmative scope metadata and controls establish the active analyses. No
finding suppression or reduced mandatory analysis axis is used.

Source compiler/CLI, Hakuryu CLI and coverage-report tests passed, and production
`go vet` passed for KIR and these packages. Progress reports were regenerated.
These are targeted results, not a claim that every repository test ran. Times
are test-group wall times, including compilation where applicable, and are not
target-runtime benchmarks.

LSan positive controls identify the unsupported ptrace environment. Those skips
provide **no leak-free evidence**. Full Valgrind provides working leak checks;
ASan uses `detect_leaks=0` independently of its other checks.

## Reproduction and limits

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeEnumFlags' -count=1 -timeout=40m
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./kir \
  -run '^TestNativeEnum' -count=1
```

The example source uses its adjacent `native-enum-flags.hpp` header; add the
examples directory to the C++ include path. Native enum headers still require
the hosted profile. The scalar flag operations allocate no result storage, while
user factories, containers and explicit payload copies retain their ordinary
costs. These APIs accept unnamed patterns and do not enforce enumerator
membership or a library-specific flag domain. They do not bind custom native
operators or add general source enum declarations.

## Progress accounting

The original 48-goal source catalog remains **2 complete / 46 partial / 0 pending**
(**4.2% complete**, **100% first-use reach**). The selected native C++ inventory
remains **6 complete / 22 partial / 9 pending** of 37; all eighteen managed API
goals remain partial. This batch expands the existing native-enum subset.
The figures do not measure whole-language completion or exhaustive C++ coverage.

## Source provenance

Kenbi was rebuilt from working-tree source based on release commit
`7102b3891caad5124bdcf47b239c021073dceea3`. Its 22-file source manifest hashes to
`038c3d0b79ac8812a6afe08b63af538d51a4d1f008ea6dce16e132159bcdbe29`.
The checksums dependency manifest hashes to
`4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53`.

Canonical SHA-256 manifests map relative filenames to file SHA-256 values in
UTF-8 JSON with sorted keys, two-space indentation and no trailing newline:

| Inventory | Files | Manifest SHA-256 |
| --- | ---: | --- |
| Frontend `.cpp` / `.hpp` | 355 | `35a7aacc6d11c5f56e3f2d31468815e3a5fc1c5dd25a5558e43d335a785fa61b` |
| Flat production KIR `.go`, excluding tests | 276 | `31b3e935490b4fcd26cd400d06ed5b7499fab00e2f5e7c047e4241f8afc171c0` |

The normal frontend snapshot binary hashes to
`edf08364beef06830526a415c5abff83a16e6de9f00dddf36fbd2c432e5b420b`.
Reuse verifies complete source, compiler/flags and binary fingerprints. The
instrumented frontend is built independently for compiler-memory verification.
Toolchain: Clang 14.0.0, GCC 11.4.0, Go 1.26.10, Valgrind 3.18.1, Linux amd64.

## Temporary-file cleanup

After all checker, compiler and test processes completed, the exact task-owned
temporary root was removed, including checker/dependency copies, Nim caches,
Go caches, frontend snapshots, instrumented objects, native binaries, manual
probe sources and raw logs. Removed allocated storage: **452.7 MiB** (unique
inodes). The permanent allocation test retains its independent Go oracle and
C++ probe for reproduction. Unrelated temporary files were left untouched.
