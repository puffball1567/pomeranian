# Owned string payload verification

Run date: 2026-11-12. [API contracts](../cpp-string-owners.md).

This workload extends the existing Box, lexical Ref and owner-array machinery
to concrete owning byte strings. The bounded/shared/weak payload profiles remain
numeric/boolean. Existing payload temporaries are moved into Box storage,
array writes and callback frames to avoid redundant character-buffer copies.

## Workloads

| Group | Scope |
| --- | --- |
| `TestCPPFrontendStringOwners` | 512 handwritten Go comparisons, eight string observations and ownership/reference flags per input pair |
| Existing six owner-array matrices | Each covers 512 input rows × twelve payload types = 6,144 cases, including strings; construction/access, extraction, layout, transfer, insertion/ranges and callbacks |
| `TestCPPFrontendStringOwnerShapes` | Seven executable graphs: six source compositions and one three-file alias/re-export/import graph |
| `TestCPPFrontendStringOwnerRejections` | Twelve programs: six ownership/lifetime violations and six frontend payload/type violations |
| `TestCPPFrontendStringOwnerAllocations` | 128 × two counted lifecycles per compiler configuration |
| `TestCPPFrontendStringOwnerCompilerMemory` | Twenty-one graphs: nine valid, six downstream ownership rejections and six frontend type rejections |
| `TestStringOwnerNativeSafety` | 128 independently constructed KIR→C++ sequences with reads, scoped references, write/move/destruction and null observations |

The standalone Go oracle copies ordinary Go strings, updates their pointee,
transfers that pointer and retains the independent copied value after releasing
the pointer. Inputs include long strings, embedded NUL and invalid UTF-8 bytes.
No encoding normalization or C-string termination is assumed. Eight observations
per row give 4,096 exact byte-string comparisons per configuration.

The existing array oracles independently manipulate Go pointer slices for
writes, replacement, extraction, stable moves, exchanges, range transfer,
compaction and payload callbacks. All twelve type families now participate.
Their string-only extension supplies 512 cases per matrix; the full six
matrices contain 36,864 cases per native configuration. Case counts are test
workload sizes, not language coverage percentages.

All seven differential workloads use Clang O0/O2, GCC, ASan/UBSan and full
Valgrind. Source compositions use Clang O0/O2, ASan/UBSan and Valgrind.
The new compiler-memory workload compares output/diagnostics and exit status
against the ordinary compiler under ASan/UBSan and full Valgrind.

## Ownership and allocation evidence

Standalone and source composition checks cover inferred read/mutable/consume
modes, const string snapshots, record fields, lexical `Ref<string>` observations,
null reference results, snapshots retained after owner destruction, temporary
record fields, source aliases and module forwarding. Standalone Ref alias publication preserves
use-site lifetime checks; exported aggregates embedding references are rejected. Lifetime rejections still
block writing/moving an observed owner, reference escape, use after transfer and
const mutation. Bounded/shared/weak string payloads, nested Box payloads and
mismatched writes remain rejected. Signature-only KIR tests require string
headers/hosted dependencies even when the function is unused.

The counted allocator probe uses long strings exceeding the tested standard
library's small-string storage. It runs separately from sanitizer/Valgrind
interposition on Clang O0/O2 and GCC and checks:

- Boxing a long literal allocates one Box and one character buffer; moving the
  constructor's payload temporary avoids an additional character copy.
- A read allocates one independent character buffer.
- Rewriting a Box or a staged array element allocates one incoming character
  buffer and releases its former buffer, retaining the Box allocation.
- Prepared insertion, bulk transfer and exchange allocate/release nothing,
  preserving both the owner and its character buffer.
- Clear releases exactly the Box and its character buffer.
- A string callback gets exactly one independent payload snapshot per element;
  its once-used snapshot moves into the callback parameter rather than copying
  again. Retaining no elements additionally releases each removed Box/buffer.
- Both complete lifecycles balance allocation and release counts.

These are measured allocator counts for the specified C++ library and workload,
not a universal allocator ABI. Ordinary string value/capture copies and callback
bodies retain their own allocation costs; string payload callbacks are not
claimed allocation-free.

## Results

The final frontend run passed all five new string-owner groups and the
existing module-type transport/rejection checks in **552.468 seconds**. The
compiler-memory group accepted/rejected all **21 source graphs** identically
under ordinary, ASan/UBSan and full Valgrind builds. New module examples,
lexical-reference restrictions, allocator counts and standalone Go comparisons
all passed with the final source-type publication implementation.

The earlier broader payload batch passed the six expanded owner-array matrices
(**36,864 cases**) and standalone string Box matrix (**512 cases**), totaling
**37,376 Go comparisons per configuration**. Its original result was fourteen
passing and four failing groups: two exposed missing standalone Ref alias
publication, and two contained obsolete rejection expectations. The alias
publication connection was implemented rather than bypassed. Tests that called
already-supported `Array<Box<int64>>` unsupported now reject genuinely
unsupported nested owner arrays; a stale channel diagnostic was corrected.
The corrected floating rejection subgroups and owner rejection group passed
in a separate run. That run also passed the full existing imported-module-type
regression, including its native/library/freestanding and compiler-memory cases
(440.833 seconds, earlier frontend inventory). It was not a second full floating
owner regression: the passing native/control/library/allocation floating
subgroups belong to the initial batch.

The final KIR owning-array/owner/reference/string-profile regression passed
in **131.028 seconds**, including 128 string-owner native sequences on GCC
O0/O2, Clang O2, ASan, UBSan and Valgrind. Unsupported Ref payload fixtures were
changed to aggregate payloads now that strings are supported; lifetime and
mutation rejection checks remain enabled. Source compiler, source CLI,
command and coverage-report tests passed, as did production `go vet` for KIR
and those tool packages.

Both frontend variants passed Kenbi before compilation: **186 translation
units / 600 function-name entries**, ownership/bounds/initialization all
explicitly file-wide, zero findings and zero unsafe vouches. Static positive
controls required double-free, unchecked-index and uninitialized-use findings.
Legacy `memoryFunctions`/`verified` counters reported zero and are not used as
scope evidence. Generated programs had their own Kenbi checks. The initial
standalone observation harness had an integer-format helper arity error;
Kenbi rejected its partial AST before native compilation. The final observer
uses ordinary C++ formatting and unchanged Go expectations.

The [CLI example](../../examples/string-owners.kirsrc) returned `42` under
ASan/UBSan, UBSan alone and an ordinary non-PIE Clang build. Full Valgrind
reported **zero errors, 5 allocations/5 frees, zero bytes/blocks at exit**.
The final CLI example also publishes numeric and string Ref aliases; it passes
Kenbi with 43 function-name entries and all three file-wide axes, and emits
byte-identical C++ to the executed program. Alias publication creates no runtime
storage and does not extend reference lifetimes.

LSan controls reported an unsupported ptrace environment. Those cases were
skipped and provide **no leak-free evidence**; working full Valgrind runs supply
the leak checks. ASan uses `detect_leaks=0` independently of its other checks.
These are targeted workload results, not a full-repository pass. The separate
[known returning-branch Kenbi report](kenbi-returning-branch.md) remains outside
this workload.

## Reproduction

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendStringOwner|^TestCPPFrontendOwnedArrays$|^TestCPPFrontendOwnedArray(Extraction|Layout|Transfer|Insertion|Callbacks)$' \
  -count=1 -timeout=30m
```

Kenbi gates the complete frontend inventory before any C++ compilation, with
file-wide ownership/bounds/initialization metadata and mandatory static positive
controls. Generated programs have separate gates. No safety vouch, finding
suppression, weakened warning flags or deliberate application-crash test is
introduced. Runtime checks use the established non-PIE sanitizer configuration.

The catalogs retain their denominators and classifications: source plan 48
(2 complete, 46 partial), low-level correspondence 37 (6 complete, 22 partial,
9 pending), managed correspondence 18 (all partial). Supporting another payload
family expands these partial goals without changing their completion scores.

## Build identity

Host: Linux amd64; Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and Valgrind 3.18.1.
The fresh release checker uses Kenbi base revision
`67a40d20961b1a4b2765696fffaf928fe6dd72f9` plus the checkout's relative-path/
nil-file fixes, with `checksums` 0.2.2. Its 21-file source/package snapshot was
compared with the checkout during final verification and remained unchanged.
No checker source modification, finding suppression or safety vouch was needed.

| Tested inventory/artifact | SHA-256 |
| --- | --- |
| Checker source/package inventory (21 files) | `d553d4704fedf66e805afd62e21bef6d73fecc3d8ae0de3dfacf64e2352a0f8f` |
| Checker binary | `6f7a6d9d47fd58c40ba2f1842ca17d267918da755ee1f0d35f8e7bb7ef980a99` |
| Checksums 0.2.2 source/package inventory | `4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53` |
| Earlier frontend source/header inventory (335 files) | `10d0a49b9b3711238781acb2d04c3351d46a34662e37f8d83f4e182a758068f4` |
| Earlier ordinary frontend binary | `dd1c42a05cbb58ba0f8c4b077c94fe0dcccd8fdbdcd0c53ca1f14d52b701210f` |
| Earlier frontend manifest | `01ca859712deb4842d3d8be211faae8cb530c52fce884ca9265dc76cb3afdbea` |
| Final frontend source/header inventory (335 files) | `23a09b9429acc287357360280dabcc956f10da126a17881c0b40db18a45c51f0` |
| Final ordinary frontend binary | `a2d109038c3a03c1022bda2672ac920229eaac0cbfff4fd4a1b1edcd10520ef9` |
| Final frontend manifest | `4c4ff601e226ac3f293358c567fe7c8c0c242a966bf56db82a6119e50fee249b` |
| Final KIR production Go inventory (246 files, excluding tests) | `c72f23295a8cbcb652481f49731fd30b8d711811a0427e6443ccd5207f6821ee` |
| Final CLI binary | `0dc8f9f746e08960bd6756eebf25ae29bc4f9104794c48200c22f9e37ca283b4` |

The final frontend adds standalone source Ref alias publication to the earlier
payload-support inventory. KIR payload/emission logic is shared between the
array comparison run and final validation. Inventories use UTF-8 JSON with
sorted relative filename keys (basenames for flat C++/KIR inventories),
two-space indentation and no trailing newline. Manifests identify the tested
artifacts, not checker soundness or whole-language completeness.

## Temporary artifacts

Task-owned generated programs, ordinary/instrumented compilers, checker and
dependency source copies, Go/Nim caches and raw working logs were removed after
recording results: 3,500 regular files, 575,450,122 logical bytes
(0.54 GiB). Cleanup was limited to the task-owned build tree.
Reproduction uses repository tests and examples without retained temporary
binaries.
