# Native C++ member operator verification

Run date: 2026-11-19 (JST). See the [feature contract](../cpp-native-operators.md),
[source example](../../examples/native-operators/main.kirsrc),
[native header](../../examples/native-operators/number.hpp) and
[discovery plan](../../examples/native-operators/selections.json).

## Accepted semantics and independent comparisons

Reviewed imports select real C++ member operators by canonical spelling and exact
native member-pointer type. Public nontemplate operators are discovered through
Clang; explicit catalogs also specialize operator templates. The workload binds
unary/binary arithmetic, overloaded scalar/class addition, comparison,
`operator()`, `operator[]`, mutable compound assignment, prefix/postfix increment,
const-rvalue consumption and explicit bool conversion. Results include native
owners with automatic destruction. Source helpers infer borrow, mutable borrow
and consume obligations through these imports.

The main handwritten Go comparison checks **512 input pairs × fourteen complete
payload/lifetime values = 7,168 Go-modeled values per working mode**, plus **512
native move assertions**. Four logical heap resources are created and destroyed
per evaluation; no resource remains live afterward. Calls use wrapping unsigned
arithmetic. Aliases, bool results, mutations, forwarding and owner-valued results
compose in one workload.

The source's consuming helper and native receiver wrapper each introduce one
by-value boundary. The result is **two native moves**, not an assumption that
casting to an rvalue itself moves an object. The handwritten C++ reference
preserves both boundaries while using native operator syntax/member calls.
Operator binding introduces no new registry, erased dispatch or reference count.
Logical native resource counters are not measurements of all process allocations
or elapsed performance.

A separate **1,024-evaluation / 15,360-complete-value** reference compares full
payload, cleanup and move arrays against handwritten C++ operators and an
independent Go checksum **18065596034523203190**. Full array comparison precedes
checksum acceptance.

## Standard library and composition

A second workload imports **std::bitset<64> directly from the standard header**,
without a custom C++ header, alias or forwarding function. Constructor, native
complement/left-shift/equality operators, owner-valued results and count methods
produce **512 pairs × four complete values = 2,048 values per mode**, checked
against handwritten Go `math/bits` computations. Large shifts use the actual
bitset zero-result semantics. The exact native size_t/u64 signature is checked
on this Linux/amd64 ABI; this run does not establish every target profile.

Four compositions return `42`: discarded temporary results, nested temporary
owner operands/results, replacement after borrowing the old owner and mutation
behind a bool conversion guard. The public CLI example returns `42`.

Four invalid source programs reject readonly mutation, reuse after rvalue
consumption, conflicting mutable/consuming aliases and saved native call values.
Six discovery selections reject ambiguous, throwing, deleted, inaccessible,
missing and unsupported conversion declarations. Five explicit invalid bindings
reject result/arity mismatch, throwing/deleted/private targets and a wrong
receiver qualifier during Kenbi's Clang parse. Rejected adapters are never
subsequently compiled or executed. No exhaustion or intentional crash test runs.

KIR unit validation covers **37 canonical operator names × three receiver
qualifiers = 111 declaration/transport combinations**, independently of native
callability. Native signature admissibility is established by the executed
compiler tests, not those lexical counts. Malformed/injected symbols, native
type/free-function symbol widening and raw specialization text reject. Catalog
resolution copies targets independently; deleted AST declarations reject before
mapping. The supported result/passing profile remains unchanged.

## Executed results

Across the batches, **eight new source groups and seven existing selected
regression groups** have passing executions. The regressions cover source class
operators, native object calls, borrowed/consuming native arguments, native
owner-valued results, nested classes and member templates. The final operator
batch uses the updated release checker with call-site lower-bound checks enabled.

Complete native values and lifetime/move traces pass in **Clang O0, Clang O2,
GCC, ASan/UBSan and full Valgrind**. Ordinary comparison modes also enable UBSan.
ASan uses non-PIE, DWARF4, `detect_leaks=0` and fatal diagnostics. Valgrind checks
all leak kinds with error exit 99. LSan's runtime positive control reports ptrace
incompatibility; skipped variants provide no leak-free evidence.

All **23 selected KIR native groups**, **56 cppbindings groups**, sourcecompiler,
sourcecli, Hakuryu CLI and binding CLI package tests pass. Coverage-report tests
and selected seven-package `go vet` pass. These focused results do not establish
a full repository regression pass.

## Static scope and memory evidence

A fresh unmodified sibling-source Kenbi release build precedes native compilation.
Static-only double-free, unchecked-index and uninitialized-read controls detect
their defects. All **209 implementation translation units / 657 reported
function-name entries** pass ownership, bounds and initialization checking in
file mode without findings, unchecked names or unsafe vouches. Implementation
`memoryFunctions=0` and `verified=0` are modeled-operation counters, not counts
of all functions or memory accesses. Locks/tagged unions are off in this profile;
those properties are not claimed as verified.

The directly checked native fixture reports **19 modeled memory functions / 19
verified / 20 reported function-name entries**, all three mandatory axes
file-wide, without findings or unsafe vouches. Reviewed borrow contracts describe
synchronous operations retaining no argument references. Signature discovery
does not invent implementation safety or non-retention guarantees.

The checker snapshot includes strengthened bounds handling for computed indices,
constant/modulo/mask limits, incremented indices, control-flow joins and
call-site enforcement of declared lower-bound invariants. These checks remain
enabled. The C++ frontend itself is unchanged in this increment;
it is rebuilt after checking before its ordinary snapshot is reused. Runtime
sanitizer evidence concerns generated native programs, not a new instrumented
frontend build.

The public example independently passes all three mandatory file-wide axes for
**37 reported function-name entries**, with **six modeled memory functions / six
verified**, no findings and no unsafe vouches. Clang O2 and ASan/UBSan return `42`.
An unsuppressed full Valgrind execution reports:

```text
in use at exit: 0 bytes in 0 blocks
total heap usage: 2 allocs, 2 frees, 76,800 bytes allocated
ERROR SUMMARY: 0 errors from 0 contexts (suppressed: 0 from 0)
```

These are whole-process totals including runtime/I/O. The optimized small
example may elide native payload allocations; its totals differ from the main
workload's explicit logical resource counters.

## Provenance

Digest convention: sort relative UTF-8 filenames; hash each filename, NUL,
complete file bytes and NUL with SHA-256. Frontend inventories include `.cpp`
and `.hpp`; production Go inventories exclude tests. Checker names include
`src/` and its package manifest; dependency names are relative to its source root.

| Inventory | Files | SHA-256 |
| --- | ---: | --- |
| C++ frontend | 381 | `6d1228e29e73f5923e38c9d640cab75933af2be7dd129865348f87e8dd6e7de5` |
| KIR production Go | 303 | `0c38996819667c7ac1306919be29a6796fc1b3f844cfcf6edc1e918305660571` |
| C++ binding production Go | 20 | `d82638865e731c3e6e63c81ad877d84c395cb9bc0bbd19df4b8666d9f5c1d5fa` |
| checksums dependency source | 7 | `a08cb0c33189f635f642999fcae974fd20b8bd437b4ee8ec15919c71926d5804` |
| Native frontend test Go sources (inventory, not execution count) | 1546 | `102d3e2df129e684a398e7e0782318686e88b62eb7c0d234360057675de744ca` |
| Operator source tests and public fixtures | 8 | `5ddf3c863a49ac1b457afa599ebd4ee10337eefb2c7dcdaa6648c7d4bd36bbde` |
| Unmodified Kenbi snapshot | 22 | `2719bcb20863a0dd7f92213f81bc2487d91747ce665b96d9576149bff9abbd0a` |

Kenbi binary SHA-256: `4160a2e3c0fc547680163e07a0746aec8565356e617fef419609862f49f764a8`.
Release build: Nim 2.2.10, `-d:release`. No checker source patch is used.
The source snapshot identifies the checker independently of later checkout changes.

Ordinary frontend profile: C++20, `-Wall -Wextra -Werror -O1 -gdwarf-4`.
Frontend binary SHA-256: `44ddf63ed8d1366fed7d2ed89ef15db6db897423988d4be64c025484c631058f`;
compiler binary SHA-256: `31925065812631303cf9af9a30b2f56427d2102667a87a9fb4ba03a306104589`.
The complete source/compiler/flags/binary snapshot is checked before reuse.
Toolchain: Clang 14.0.0, GCC 11.4.0, Go 1.26.10 linux/amd64, Valgrind 3.18.1.
These executions do not establish other platform/ABI profiles.

## Progress and reproduction

Source plan: **2 closed / 46 partial / 0 pending of 48**. Selected low-level
correspondence: **6 closed / 23 partial / 8 pending of 37**, still **29/37 usable
scopes (78.4%)**. Managed API inventory: **0 closed / 18 partial / 0 pending of
18**. This increment expands existing native class/operator/discovery scopes;
it does not add a new completed row. Catalog version 3, row goals, denominator
and fingerprint are retained. These are work-list counts, not overall language
completion or exhaustive C++ grammar coverage.

Prepare a fresh release checker and isolated temporary/cache directories, set
`KIR_KENBI` to the checker, then run:

```sh
go test -count=1 -v -timeout=40m ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeOperator'
go test ./kir -run '^TestNative(Object|MemberTemplate|Operator|Receiver|OwnerResult|Consuming|Argument)'
go test ./internal/cppbindings ./tools/coverage-report
```

The native harness runs positive controls and the complete implementation gate
before native compilation. Named imports are eager function calls, including
native logical operators. General infix/ADL/free operators, reference-valued
results and arbitrary conversions remain separate work.

Task-local source/checker snapshots, native binaries, verification inputs and
caches were removed after verification processes completed. Unique allocated
storage removed: **430,772,224 bytes**, counted once per filesystem device/inode
using allocated blocks × 512, including directory blocks.
