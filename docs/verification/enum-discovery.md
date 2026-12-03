# Scoped enum declaration discovery verification

Date: 2026-11-08.

This records the first enum discovery profile. Subsequent
[class/switch support](enum-operations.md) extends the constructor/method and
switch limits recorded below.

This increment connects selected Clang enum declarations to the existing
[native enum profile](../cpp-native-enums.md#declaration-discovery). It extends
the importer, catalog generator and integration coverage. The C++ frontend and
native enum runtime/emitter semantics are unchanged.

## Contract and behavior

Plans select ordinary functions or named constants with `kind: "enum-member"`.
Types, arity, canonical enum identity, target-exact integer representation and
value/const-reference modes come from Clang declarations. Effects and retention
promises remain reviewed plan inputs. A member selection emits the native
enumerator expression rather than evaluating its integer constant in Go.

The integration plan contains **46 selections**: 24 members across eight fixed
integer widths, eight value echoes, eight const-reference selectors, one member
of a distinct enum and five effect/counter functions. Each discovered signature
is compared with the corresponding reviewed catalog signature. The plan
contains no parameter/result types or arities to copy into those signatures.

The generated catalog feeds the same independent handwritten Go model as the
[native enum report](native-enums.md): **64 inputs × 179 observations**, covering
all eight signed/unsigned representations, high words, unnamed representable
values, copies, array/record snapshots, comparisons, const-reference calls,
layout queries and ordered effects. This counts corpus observations, not
exhaustive C++ syntax, API coverage or all possible enum values.

Additional declaration tests cover global/namespaced types, directly nested
public class enums, `enum struct`, default scoped representations, forward
declarations, duplicate-valued enumerators, cross-namespace alias chains, static
functions and explicit value/const-reference overload choices. Name-lookup
tests distinguish an inner enum from an outer scalar alias and preserve a
leading `::` when a global enum is shadowed. Filtered Clang declarations with
the same short name retain their qualified enum identity.

Three synthetic declaration transports check all eight representations under
ILP32, LP64 and LLP64 probe models. They assert exact builtin type identity,
including `long` versus `long long`; they are not cross-target executions.

## Admission and rejection

Thirteen negative declaration selections reject unscoped enums, char16_t/bool
representations, private/missing members, custom comparison operators, using an
enumerator as a function, using a type as an enumerator, ambiguous functions,
reference results, mutable references, pointer signatures and enum-valued owner
methods. Each negative plan also selects a valid member, so rejection must
produce **no partial catalog**. Four plan mutations reject unknown kinds,
stateful members, member borrow promises and member signature overrides.
Conflicting structural enum declarations also reject.

Clang performs AST queries and checks the actual generated exact-signature
adapters with `-fsyntax-only`. Unsupported comparison operators, inaccessible
declarations and mismatched types cannot escape as an apparently usable catalog.
These negative probes are never linked or executed. Discovery retains the
existing shared AST byte budget, deadline, bounded diagnostics and strict JSON
plan validation; it adds no persistent AST cache.

## Native and memory checks

Before native compilation, a fresh checker built from the current 21-file
Nim/nimble CLI inventory passes the static positive controls and gates all
**163 frontend translation units / 547 reported function-name entries**.
Ownership, bounds and initialization are `mode=file`; there are no findings or
unsafe vouches. The frontend reports zero modeled memory functions; that does
not count all memory operations or constitute exhaustive path coverage.

Native enum fixture and generated translation units receive their own Kenbi
checks before compilation. Generated code uses the existing enum values and
adapters, with no enum owner box, reference counter or manual release API.
Reviewed external purity/non-retention promises remain separate from automatic
Kenbi proof.

The matrix runs with Clang O0/O2 plus UBSan, GCC/UBSan, ASan/UBSan and full
Valgrind. Source-module values run under O2, ASan/UBSan and Valgrind. Separate
library/client translation units add O0 and preserve all 64 × 179 observations;
their scalar C export returns **258** without exposing private native enum types.
The binding CLI and source CLI produce an executable returning **42**. The
repository's two-selection enum example also returns **42** under O2,
ASan/UBSan and Valgrind, with deterministic emitted C++.

The initial combined native batch passed in **565.672s**, including a fresh
ordinary frontend build. It also reran existing 64 × 16 class-discovery,
64 × 16 free-function discovery and 64 × 179 handwritten enum-catalog matrices
in their five active native modes. Final importer validation uses the same
source/compiler/binary-fingerprinted ordinary frontend snapshot with a fresh
Kenbi gate; it does not reuse an instrumented build.

The final combined native batch passed in **233.403s** after the name-lookup
fixes. It reran the discovered enum matrix, source modules, separate library
clients, CLI, repository example and all three existing native matrices above.
All active ASan/UBSan and full Valgrind checks passed without a reported error.
The example group passed in **4.50s**, enum matrix in **11.91s**, modules in
**8.84s**, library/client group in **11.93s**, and CLI group in **5.14s**.

LSan is credited only if its independent leak control works. Ptrace
incompatibility is recorded as a skip, without leak-free credit.
Five unique LSan groups skipped on that basis in the combined runs; rerunning a
group is not additional coverage. No LSan leak-free result is claimed.
No native concurrent operation is introduced; this increment makes no native TSan claim.
The importer itself is Go code and receives Go race verification. The unchanged
C++ frontend's prior ASan/UBSan/Valgrind compiler-input results are recorded in
the earlier enum report; this increment does not claim a new instrumented
frontend build.

All five related Go packages passed: importer **74.745s**, binding CLI
**1.999s**, source compiler driver **0.226s**, source CLI **0.065s**, and
capability reporting **32.936s**. Go race checks passed for the importer in
**78.347s** and binding CLI in **2.794s**. Formatting and scoped Go vet passed.

## Progress accounting and limits

The selected correspondence inventory stays at **6 supported / 22 partial /
9 pending low-level rows**, or **28/37 with usable scope**. High-level rows stay
**18 partial**. The original mixed source plan remains **2 supported / 46
partial / 0 pending**, or **48/48 usable**. The denominator and goal fingerprint
are unchanged. This increment expands existing enum/header-discovery rows;
it does not close their full acceptance goals or increase the first-use count.

Source enum definitions, source enum-alias publication, enum switches, unscoped
semantics, enum-valued constructors/instance methods, public native enum ABI,
arbitrary class/template/header discovery and inferred safety remain outside
this increment. No whole-repository regression, freestanding enum profile or
cross-platform execution is claimed. Previously recorded broader KIR test
failures are not reclassified as passing by these focused importer checks.

## Reproduction

```sh
export KIR_KENBI=<path-to-fresh-checker>
go test -buildvcs=false ./internal/cppbindings ./internal/bindingcli \
  ./internal/sourcecompiler ./internal/sourcecli ./tools/coverage-report -count=1
go test -buildvcs=false -race ./internal/cppbindings ./internal/bindingcli -count=1
go test -buildvcs=false \
  ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(EnumDiscovery|HeaderDiscovery$|ClassDiscovery$|NativeEnums$)' \
  -count=1 -v -timeout=30m
```

The runnable selection plan is
[examples/native-enums/selections.json](../../examples/native-enums/selections.json).

## Source provenance

Checker base revision: `9843f11d3d44523dd57cf89c27bcc838d81cbf63`.
Its 21 copied CLI source files matched the current source tree after validation.
The 292 frontend source/header files matched the compiled ordinary snapshot.
Inventory fingerprints use sorted project-relative paths and SHA256 values as
sorted, two-space-indented JSON without a final newline.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `0f487f824c3479630ac1bc641ff1479ca123ecac155b6ae513b9c67963c6fb0c` |
| Checker executable | `4c1a36468e6029fe6bcff3d3a909ba665f3f5375490bae4c04b9cbe8d0884c2b` |
| Frontend source inventory | `77f11e65d27de79c7e16b1ff7271b1fcef2ab1c415a4a99e11a1073dad7155c9` |
| internal/cppbindings/discovery_enums.go | `7587cbbbf88645019a5e5f7f8828c60d5481ce2574dcd8100e289955ef52b986` |
| internal/cppbindings/discovery_ast.go | `a0fabf61511de1b3bd5cd9d92085604303a1a9de973553c529a27f1916eab6cb` |
| internal/cppbindings/discovery_types.go | `1871596f55ff46756515d18d9961a6ce1597298e94f7a2f1aa3c6a17a0e1febe` |
| internal/cppbindings/discovery_queries.go | `d1f2ae81b7c1644628a0b303d2e365bb844d93cfda00de516361adc784df5d8e` |
| internal/cppbindings/discovery_query_aliases.go | `93d678dddffe421eadbc199fe00b0bc3cb4ec8069b187be965ce4185b3fafc28` |
| examples/native-enums/selections.json | `9b5a73794571f6c9f14215ca0a424411c18ffa433289a0113976718b5fa1514a` |

Executed tools: Linux x86_64, Clang **14.0.0**, GCC **11.4.0**, Valgrind **3.18.1**.

## Temporary artifacts

After the final source/result audit, the task-owned temporary directory and its
locator were removed: **4,211 files / 347,429,914 logical bytes**
(331.3 MiB). This includes copied checker sources, Go/Nim caches,
the ordinary frontend snapshot, generated catalogs/probes, binaries and raw logs.
Only this task's artifacts were removed; results, source fingerprints and
reproduction instructions remain in this report.
