# Verification results

This report records the latest local verification of the checked source tree.
It makes the Go semantic comparison and ARC native-safety evidence reviewable
without claiming support beyond the documented profile.

## Scope

- Go semantics: module-selected 1.23 through 1.27
- Verified Go toolchain families: 1.23, 1.26, and 1.27 on Linux AMD64. The K2a
  ownership, K2b branch-return, K2c else-if, K2d lexical-scope, K2e integer-update,
  K2f source-preparation, and K2g simultaneous-assignment increments are checked on 1.23.5.
  K2h grouped/multi-name declarations are also checked on 1.23.5.
  K3a's initial direct Kinmokusei frontend bridge is checked on 1.23.5 as a
  separate integration module, not a full frontend-language matrix.
  K3b extends that bridge with fixed-width integer updates on the same toolchain.
  K3c adds local constant bindings and exact typed constant folding on 1.23.5.
  K3d adds fixed-width contextual typing for nonconstant shifts on 1.23.5.
  K3e adds scalar while loops through the direct bridge and both KIR backends.
  K3f connects unlabeled break/continue within those loops on Go 1.23.5.
  K3g adds direct-source scalar three-clause for normalization on 1.23.5.
  K3h adds void functions, direct call statements and call-only for clauses,
  with constructed-KIR void ownership and trusted foreign-C++ call tests.
  K3i adds scalar value switch and fixed-width integer range, and separates
  syntax/type/control-flow/ownership/emission responsibilities into feature files.
  K5a adds explicitly trusted scalar foreign-C++ calls from constructed KIR on
  1.23.5; it does not connect source imports or kenbi verification.
  K5b adds ordered stateful scalar foreign calls on the same toolchain.
  The 1.26/1.27 results below are preceding baseline evidence, not K2a–K2g reruns; that
  1.27.1 baseline includes successful direct-C LSan evidence for all five fixtures
- Generated targets: Nim 2.2 with hosted `--mm:arc`, F2a freestanding
  `--mm:none`, F2b direct C generated from serialized typed IR, and KIR-generated
  Go/C++20 (freestanding scalar or explicitly hosted owned-scalar modules)
- Memory-manager contract: hosted generated artifacts use ARC; ORC is rejected
  as nondeterministic for strict embedded and hard-real-time targets; the F2a
  freestanding object permits no memory manager or managed references
- Native target: Linux AMD64 hosted artifacts and standalone AMD64 relocatable
  F2a Nim/F2b direct-C objects
- Ownership workloads: owned/weak object trees, byte buffers, scalar maps, and
  generation-checked opaque handles
- Differential rule: handwritten Go and generated Nim must match the same
  independent fixture oracle; F2b additionally requires the IR-generated C
  object to match both

## Latest run

Date: 2026-09-11

### C++ memory-safety evidence index

This index summarizes executed workloads, not a proof that every generated
program is memory-safe. Test implementations and their rejection cases are
retained in the repository; detailed run boundaries and earlier failures are
recorded in the increment sections below. Temporary executables and caches
are not evidence archives and are removed after verification.

| Test | Executed scope | Allocation evidence | Valgrind / ASan / UBSan | Standalone LSan |
| --- | --- | --- | --- | --- |
| Integration `TestSourceBridgeExportDifferential` | 2,912 inputs plus entry; explicit/legacy modules, private helpers, same-name exports, generic values and components | Checked source visibility; directives add no runtime module/loader, initializer, ownership operation or C ABI flag | Pass / Pass / Pass | Separate run passed after detecting the 32-byte positive control. See K3y. |
| Integration `TestSourceBridgeMethodDifferential` | 2,912 inputs plus entry; defined integers/boolean, enum receivers, recursion/chaining, module dispatch and component/callback composition | Private by-value scalar helpers; no receiver box, vtable or captured environment introduced | Pass / Pass / Pass | Separate run passed after detecting the 32-byte positive control. See K3x. |
| Integration `TestSourceBridgeEnumDifferential` | 2,912 inputs plus entry; eight integer bases, nominal source checks, conversion, switches, arrays/records, callbacks and generic/module composition | Exact scalar representation; no enum wrapper, descriptor or runtime membership check introduced | Pass / Pass / Pass | Separate run passed after detecting the 32-byte positive control. See K3w. |
| Integration `TestSourceBridgeGlobalConstantDifferential` | 2,184 inputs plus entry; shared typed constants, masks, imported aliases, shadowing and generic/component use | Typed literal substitution; no runtime global storage or initializer introduced | Pass / Pass / Pass | Separate run passed after detecting the 32-byte positive control. See K3v. |
| Integration `TestSourceBridgeModuleDifferential` | 1,456 inputs plus entry; five-file graph, shared generics, alias/callback imports and colliding helper names | Closed-program value linking; no module object, loader or ownership wrapper added | Pass / Pass / Pass | Separate run passed after detecting the 32-byte positive control. See K3u. |
| Integration `TestSourceBridgeGenericAliasDifferential` | 2,912 inputs plus entry; generic props/arrays/callback aliases and inference | Expanded concrete values; no alias wrapper allocation | Pass / Pass / Pass | Separate run passed after the 32-byte positive control. See K3t. |
| Integration `TestSourceBridgeMinMaxDifferential` | 3,640 inputs plus entry; eight integer widths, exact folding, shifts and clamping | Native scalar temporaries; no argument container | Pass / Pass / Pass | Separate run passed after the 32-byte positive control. See K3t. |
| `TestMinMaxForeignDifferential` | 480 inputs plus entry; eager/nested effects, state, trace and call count | Once-only value staging | Pass / Pass / Pass | Separate run passed after the 32-byte positive control. See K3t. |
| `TestMinMaxOwnedBodyNativeSafety` | 1,024 calls with two body-local owners per iteration, each result 42 | Automatic release inside each scalar helper | Pass / Pass / Pass | Separate run passed after the 32-byte positive control. See K3t. |
| Integration `TestSourceBridgeGenericDifferential` | 3,640 inputs plus entry; explicit/inferred generic calls, numeric constraints, array/props transforms, callbacks and recursion | Concrete value functions; no runtime generic dictionary or erased box | Pass / Pass / Pass | Separate compatible run passed after a 32-byte positive control. See K3s. |
| Integration `TestSourceBridgeFunctionNilDifferential` | 1,820 inputs plus entry; nullable callbacks, guards, reset and value storage | Typed null function pointers; no optional box | Pass / Pass / Pass | Separate compatible run passed after a 32-byte positive control. See K3r. |
| `TestFunctionNilForeignDifferential` | 480 inputs plus entry; nil-producing calls, logical guards, storage and observable effects | Once-only native value staging; no managed callable allocation | Pass / Pass / Pass | Separate compatible run passed after a 32-byte positive control. See K3r. |
| `TestFunctionNilOwnedGuardNativeSafety` | 1,024 guarded calls, each returning 42, with callback-body owners | Automatic body-local owner release; nil reset needs no release | Pass / Pass / Pass | Separate compatible run passed after a 32-byte positive control. See K3r. |
| Integration `TestSourceBridgeCallbackStorageDifferential` | 2,184 inputs plus entry; callbacks in nested props/arrays, copying, replacement, range snapshots and temporary roots | Native function fields/elements; no capture allocation | Pass / Pass / Pass | Separate compatible run passed after a 32-byte positive control. See K3q. |
| `TestCallbackStorageForeignDifferential` | 640 inputs plus entry; stored callback construction/selection/assignment with result, trace and count comparison | Value/pointer staging; no shared mutable callback slot | Pass / Pass / Pass | Separate compatible run passed after a 32-byte positive control. See K3q. |
| `TestCallbackStorageOwnedBodyNativeSafety` | 1,024 calls through a nested stored callback, each returning 42, with an owner created in the callback body | Automatic body-local owner release; no captured owner or user manual release | Pass / Pass / Pass | Separate compatible run passed after a 32-byte positive control. See K3q. |
| Integration `TestSourceBridgeFunctionValueDifferential` | 2,184 inputs plus entry; capture-free callback arguments/results, mutable slots, anonymous arrows and higher-order value signatures | C++ function pointers without callable boxes or capture allocation | Pass / Pass / Pass | Separate compatible run passed after a 32-byte positive control. See K3p. |
| `TestFunctionValueForeignDifferential` | 480 inputs plus entry; callee selection, actuals, nested invocation and sibling calls; result, trace and count compared | Once-only value staging; foreign callback ABI remains rejected | Pass / Pass / Pass | Separate compatible run passed after a 32-byte positive control. See K3p. |
| `TestFunctionValueOwnedBodyNativeSafety` | 1,024 native calls, each returning 42, with hosted owned storage inside the callback | Automatic body-local owner release; no managed payload in callable signatures | Pass / Pass / Pass | Separate compatible run passed after a 32-byte positive control. See K3p. |
| Integration `TestSourceBridgeValuePathDifferential` | 10,556 inputs plus entry; mixed record/array reads, stores and eight-width updates | Checked native value addresses; no managed path storage | Pass / Pass / Pass | Separate compatible run passed after a 32-byte positive control. See K3o. |
| `TestValuePathOwnedSelectorNativeSafety` | 1,024 calls with a hosted temporary scalar owner in a selector; each returns 42 | Automatic owned temporary release; no owner-bearing record fields or source-owner connection | Pass / Pass / Pass | Separate compatible run passed after a 32-byte positive control. See K3o. |
| `TestValuePathForeignDifferential` | 1,200 inputs plus entry; mixed paths composed with trusted native scalar effects, trace and call counts | Once-only selector/RHS staging; no copied intermediate container for the address | Pass / Pass / Pass | Separate compatible run passed after a 32-byte positive control. See K3o. |
| Integration `TestSourceBridgeRecordDifferential` | 2,184 inputs plus entry; named/nested value props, array composition and field updates | Native value fields; no managed record allocation | Pass / Pass / Pass | Separate compatible run passed after a 32-byte positive control. See K3n. |
| `TestRecordForeignSequencing` | 640 inputs plus entry; internal record construction/copy composed with trusted native scalar effects; result, trace and call count compared | Value staging; no managed fields or foreign record layout claim | Pass / Pass / Pass | Separate compatible run passed after a 32-byte positive control. See K3n. |
| Integration `TestSourceBridgeArrowDifferential` | 1,092 inputs plus entry; capture-free const arrows, nested helpers and value-array composition | Ordinary direct functions; no function object or capture allocation | Pass / Pass / Pass | Separate compatible run passed after a 32-byte positive control. See K3m. |
| `TestExecutableNativeSafety` | Production hosted executable output, including nested array calls; expected printed result | Scalar/value-array driver; no managed capture storage | Pass / Pass / Pass | Separate compatible run passed after a 32-byte positive control. See K3m. |
| Integration `TestSourceBridgeSwitchDifferential` | 1,820 inputs plus entry; eight integer widths, bool, dynamic/multiple cases, default, fallthrough and nested jump targets | Native scalar dispatch; owner-bearing switch joins rejected | Pass / Pass / Pass | Compatible non-PIE run passed after a 32-byte positive control. See K3i. |
| Integration `TestSourceBridgeRangeDifferential` | 1,820 inputs plus entry; all integer widths, bound snapshots, iteration rebinding and nested switch/loop jumps | Native scalar bound/counter slots; no managed iteration allocation | Pass / Pass / Pass | Compatible non-PIE run passed after a 32-byte positive control. See K3i. |
| `TestSwitchForeignDifferential` | 480 inputs plus entry; separately linked native C++ case/subject effects with result/state/trace/call-count comparison | Scalar dispatch and sequencing; no foreign owners | Pass / Pass / Pass | Compatible non-PIE run passed after a 32-byte positive control. See K3i. |
| Integration `TestSourceBridgeCallDifferential` | 1,456 inputs plus entry; void/scalar call statements, recursion, return paths and for call clauses | Scalar output; no source-owner connection | Pass / Pass / Pass | Compatible non-PIE run passed after a 32-byte positive control; restricted run skipped. See K3h. |
| `TestVoidOwnedDifferentialAndNativeSafety` | 788 inputs; nine payload types; borrow/consume through void functions, bare return and fallthrough cleanup | Three allocations per case; at most one live simultaneously; zero afterward | Pass / Pass / Pass | Compatible non-PIE run passed after a 32-byte positive control; restricted run skipped. See K3h. |
| `TestVoidForeignDifferential` | 640 inputs plus entry; native void overloads, local/recursive calls, state, rolling trace and call counts | Scalar sequencing; no foreign owners | Pass / Pass / Pass | Compatible non-PIE run passed after a 32-byte positive control; restricted run skipped. See K3h. |
| `TestOwnedScalarDifferentialAndNativeSafety` | 788 inputs; nine payload types; repeated reads, transfer, replacement, reinitialization, cleanup | Four allocations per case; zero live afterward | Pass / Pass / Pass | Restricted rerun skipped under ptrace; earlier diagnostic-free crash retained in K2b record. No LSan pass claim. |
| `TestOwnedBranchReturnDifferentialAndNativeSafety` | 788 inputs; nine payload types; three return paths including cleanup of an unreturned owner | Expected one or two allocations per case; zero live afterward | Pass / Pass / Pass | Restricted rerun skipped under ptrace; earlier diagnostic-free crash retained. No LSan pass claim. |
| `TestKIRBranchReturnSourceDifferential` | 292 source-to-KIR Go/C++ input comparisons; early and all-path returns | Generated scalar logic has no managed allocation | Pass / Pass / Pass in K2c regression | Separated from the final regression; no completed pass evidence for this workload. |
| `TestKIRElseIfSourceDifferential` | 438 source-to-KIR Go/C++ input comparisons; conditional evaluation and branch scopes | Generated scalar logic has no managed allocation | Pass / Pass / Pass | Pass in a separate compatible targeted run; initial restricted run skipped. This does not certify the owned-storage workloads. |
| `TestOwnedScopeDifferentialAndNativeSafety` | 788 inputs; nine payload types; normal block exit and early return | Three allocations per case; at most two live simultaneously; zero afterward | Pass / Pass / Pass | Pass in a compatible targeted K2d run; initial restricted run skipped under ptrace. |
| `TestKIRIfInitializerSourceDifferential` | 584 source-to-KIR Go/C++ comparisons; initializer evaluation, shadowing and lexical blocks | Scalar output; production freestanding symbol/state gates also pass | Pass / Pass / Pass | Pass in a compatible targeted K2d run; initial restricted run skipped under ptrace. |
| `TestKIRScalarUpdateSourceDifferential` | 10,504 comparisons; eight integer types, eleven compound operators and increment/decrement | Scalar-only generated logic; no managed allocation; production freestanding object gates pass | Pass / Pass / Pass after the K2e promotion fix, including the K2f route regression | Pass in compatible targeted K2e and K2f runs; restricted runs skipped under ptrace. |
| `TestKIRScalarAssignmentSourceDifferential` | 1,296 comparisons; simultaneous assignment, mixed declarations, repeated targets, scoped initializers, bool and eight integer types | Scalar temporaries; no managed allocation; production freestanding gates pass | Pass / Pass / Pass | Compatible repeat passed; restricted skip and preceding diagnostic-free segmentation fault are retained in K2g below. |
| `TestKIRScalarDeclarationSourceDifferential` | 810 comparisons; multi-name/grouped declarations, initialized/zero/blank bindings, shadowing, bool and eight integer types | Scalar output; production freestanding gates pass | Pass / Pass / Pass | Compatible targeted run passed; restricted ptrace run skipped. |
| Integration `TestSourceBridgeNativeDifferential` | Actual Kinmokusei source -> checked AST -> KIR; 584 inputs plus an entry-function probe against independent Go | Scalar output; no managed-owner source connection | Pass / Pass / Pass | Non-PIE Linux run passed after a positive leak-detection control; preceding PIE failures and independent empty-program probe are recorded in K3a. |
| Integration `TestSourceBridgeUpdateDifferential` | Actual Kinmokusei source; 9,464 inputs, eight integer widths and 13 updates, plus an entry probe | Scalar values only; no added managed allocation | Pass / Pass / Pass | Non-PIE run passed after the 32-byte positive control; initial restricted run skipped under ptrace. See K3b. |
| Integration `TestSourceBridgeConstantDifferential` | Actual Kinmokusei source; 1,456 inputs, fixed-width/boolean constants, runtime snapshots and typed folding, plus an entry probe | Pure bindings fold away; runtime bindings use native scalar slots | Pass / Pass / Pass | Compatible non-PIE run passed after a 32-byte positive control; restricted control skipped under ptrace. See K3c. |
| Integration `TestSourceBridgeContextDifferential` | Actual Kinmokusei source; 7,304 inputs, eight integer widths and eleven expression contexts, plus an entry probe | Compile-time type propagation; existing native scalar arithmetic | Pass / Pass / Pass | Compatible non-PIE run passed after a 32-byte positive control; restricted control skipped under ptrace. See K3d. |
| Integration `TestSourceBridgeWhileDifferential` | Actual Kinmokusei source; 1,456 inputs, eight integer widths, nested loops and early returns, plus an entry probe | Scalar loop values; ownership-bearing loop values rejected | Pass / Pass / Pass after the self-comparison emission fix | Compatible non-PIE run passed after a 32-byte positive control; restricted control skipped. See K3e. |
| Integration `TestSourceBridgeJumpDifferential` | Actual Kinmokusei source; 1,456 inputs, eight integer widths, nested break/continue and mixed return paths, plus an entry probe | Native scalar control flow; ownership-bearing loop values remain rejected | Pass / Pass / Pass | Compatible non-PIE run passed after a 32-byte positive control; restricted control skipped. See K3f. |
| Integration `TestSourceBridgeForDifferential` | Actual Kinmokusei source; 2,457 inputs plus entry probe; for clauses, scopes, nested targets and guarded failing posts | Scoped scalar while normalization; no added managed allocation or first-iteration flag | Pass / Pass / Pass | Compatible non-PIE run passed after a 32-byte positive control; restricted control skipped. See K3g. |
| `TestForeignCPPDifferential` | Constructed KIR calls a separately compiled C++ library: 720 inputs across nine scalar overloads, plus nested/nullary entry probe, against handwritten Go | Scalar values; ten explicitly trusted declarations, no foreign owners | Pass / Pass / Pass | Compatible non-PIE run passed after detecting the deliberate 32-byte leak; restricted control skipped. See K5a. |
| `TestForeignEffectsDifferential` | Constructed KIR: 1,280 inputs plus entry probe; result/state/rolling tag trace/call-count comparison with handwritten Go | Native scalar sequencing; no heap-backed argument frame or foreign owners | Pass / Pass / Pass | Compatible non-PIE run passed after the 32-byte positive control; restricted control skipped. See K5b. |

For the owned suites, exact allocation counts are checked by the plain C++
executable. Instrumented executables use the default allocator without the
counter overrides, so the tools independently observe allocation and release.
ASan runs with leak detection disabled; it is not substituted for standalone
LSan. Valgrind treats reported leak errors as failures. The tests also compare
observable results with handwritten Go; a clean memory-tool run alone is not
semantic-equivalence evidence. Compile-time rejection tests cover misuse that
must never reach native execution.

Focused reproduction from the project root:

```sh
go test -count=1 -v ./kir \
  -run 'TestOwned(Scalar|BranchReturn|Scope)DifferentialAndNativeSafety'
go test -count=1 -v ./internal/compiler \
  -run 'TestKIR(BranchReturn|ElseIf|IfInitializer|ScalarUpdate|ScalarAssignment)SourceDifferential'
```

LSan requires an execution environment permitting its thread-suspension checks.
A skip, startup crash, or missing tool must remain visible rather than being
converted to pass evidence. Future published run records should identify the
revision or artifact digest, workload/input count, compiler/tool versions,
sanitizer options, exit status, and any retained diagnostic summary. Do not
infer missing historical metadata from the present environment.

### Performance evidence is separate

No comparative performance benchmark is yet recorded for KIR's concrete owned
storage. Memory-tool success, allocation-count assertions, `-O0`/`-O2` result
agreement, and test-suite elapsed times do not establish runtime speed or a
maximum-latency guarantee. See the performance boundary in
[memory-management.md](memory-management.md).

### K3y explicit source module exports

Checked declaration exports, named export lists and empty lists now connect
supported Kinmokusei declarations through relative imports to both outputs.
The frontend owns per-file visibility, public/private eligibility and linked
declaration resolution. The bridge checks each export's local identity, file,
linked name and uniqueness before ordinary value lowering. It does not infer
a target public API or turn source visibility into C ABI linkage.

The six-file matrix adds **91 values × 32 paths = 2,912 inputs plus entry**
against independent handwritten Go. It covers inline/list spellings, lists
before declarations, multiple/empty lists, legacy compatibility, private
helpers/constants, same-named public/private helpers in separate modules,
eight-width constants and wrapping, generic constraints/props/fixed arrays,
callbacks and optional callbacks, enum/defined values, methods and component
composition. Six dynamic failures compare handwritten/generated Go panics
with C++ O0/O2 traps, including argument-call failure before surrounding
arithmetic and imported array index failures.

Twenty invalid source graphs reject private or unimported names, missing and
duplicate exports, imported-binding/default/star/aliased re-exports, unsupported
exported shapes, runtime globals and source C ABI declarations. Metadata checks
reject incomplete or foreign declaration identities, inconsistent names/files
and duplicate selections. Empty export lists and multiple root files retain
their distinct visibility behavior. A local entry need not be exported, while
an exported dependency does not implicitly become a root entry.

Immutable AST reuse and relocation preserve serialized KIR. Reordering or
removing only the already-checked export directives leaves runtime KIR
identical; declarations and resolved uses are not changed by that probe.
Only the existing selected entry receives its C ABI flag. These tests do not
establish binary-symbol confidentiality or an external Go/C++ library API.
The three-file `examples/components/exports/main.km` prints 42 through both
production executable targets without a handwritten entry driver.

| Verification | Executed result |
| --- | --- |
| Focused export selection | Passed, 4.156 s: differential, six failure paths, twenty rejections, metadata, per-file/root and identity checks. C++ O0/O2, Valgrind, ASan and UBSan passed. |
| Standalone LSan | Passed separately, 1.212 s; non-PIE instrumentation first detected a deliberate 32-byte leak with expected exit 23. |
| Full direct frontend regression | Passed, 96.062 s: all 27 matrices, 94,611 inputs plus 27 entries, 84 dynamic failure paths, rejection and identity tests. LSan was explicitly separated; no other gates were skipped. |
| Production CLI regression | All thirteen Go/C++ executable examples passed, 7.992 s; the focused exported-component example also passed separately, 0.635 s. |
| Report and launcher regression | Passed, 9.379 s / 0.003 s; fixed goal identities/denominators, evidence references and generated progress documentation checked. |

The initial source fixture passed an inline literal to an explicitly generic
fixed-array parameter, which the current frontend inferred as a slice. The
matrix uses a typed fixed-array local instead; no array inference rule was
changed or bypassed. Explicit source exports were previously a deliberate
bridge rejection boundary; that boundary is now replaced by checked mapping
validation and the positive/negative source workloads above.

Tools: Go 1.23.5, GCC 11.4.0, Clang 14.0.0 and Valgrind 3.18.1 on Linux AMD64.
ASan uses `detect_leaks=0`; the standalone LSan run supplies independent LSan
evidence. Changed files pass formatting checks and root `go vet ./...` passed.
The nested frontend module uses its own default Go test vet checks. No new
concurrency calls for TSan in this workload.

Export directives add no runtime allocation, loader, initialization routine,
reference count, manual release or ownership transfer. This is not a general
memory-safety proof, comparative speed measurement or WCET bound. Root native
emitters, ownership storage and the retained legacy compiler were unchanged
and their full suites were not rerun; K3t retains their preceding full-suite
evidence. KIR-to-Go-to-Nim-to-C remains a separate unconnected pipeline goal.

| Artifact | SHA-256 |
| --- | --- |
| Export-module KIR | `d56c09387f082ab19dc72761a8dbe588e4bf4e8a8d525b71085af95fe691e552` |
| Emitted C++ | `018bfd6ce61218b1a5f1c07c6079616f0af4627200856748fec020a2327eeb06` |

Focused reproduction:

```sh
go run ./tools/kinmokusei-bridge -frontend-root <path-to-kinmokusei> -test -run Export
```

This expands the existing partial module goal without changing goal IDs,
definitions, counts or denominators. Go remains **2/44 = 4.5% complete** and
**23/44 = 52.3% including partial**; C++ remains **2/48 = 4.2%** and
**26/48 = 54.2%**. Retained Go-to-Nim remains **29/87 = 33.3%** and
**67/87 = 77.0%**. Public Go package/C++ library APIs, source C ABI exports and
re-exports remain outstanding; see [source modules and exports](module-exports.md).

### K3x scalar defined types and value methods

Nongeneric distinct fixed-width integer and boolean types now connect to both
outputs, including chained bases, transparent aliases and typed constants.
External direct value-receiver methods on those types and fixed-width enums
become ordinary private helpers with an explicit value parameter. Dispatch
uses the checked method declaration identity, so same-width types and
same-named methods in different modules retain distinct implementations.

The five-file matrix compares **91 values × 32 paths = 2,912 inputs plus entry**
against independently handwritten Go using actual defined types and receiver
methods. It covers all eight integer widths, nominal boolean conversions,
defined enum bases, arithmetic wraparound, scalar copies, recursive/chained
methods, array/record receivers and results, capture-free callback arguments
and results, generic helpers and local arrows inside methods, named integer
range, method visibility and component-style use. Eight failure paths compare
handwritten/generated Go panics with C++ O0/O2 traps, including an argument
call that panics before surrounding receiver arithmetic is evaluated.

Twenty-one rejected sources cover private cross-module calls, method values,
pointer receivers, captured `this`, variadic methods, nominal mismatches,
unsupported underlying shapes and constant overflow. Separate tests cover
immutable checked-AST reuse, relocated module graphs, invalid receiver identity,
ordinary-helper name collisions and preventing a method from becoming a
standalone program entry. The two-file component example at
`examples/components/methods/main.km` prints 42 through both production CLI
targets without a handwritten entry driver.

| Verification | Executed result |
| --- | --- |
| New differential and eight failure paths | Passed, 4.545 s first selection. Generated Go/C++ O0/O2 agree with handwritten Go; Valgrind, ASan and UBSan passed. |
| Standalone LSan | Passed separately, 1.057 s; non-PIE instrumentation first detected an intentional 32-byte leak with expected exit 23. |
| Final full direct frontend regression | Passed, 84.044 s: all 26 matrices, 91,699 inputs plus 26 entries, 78 dynamic failure paths, rejection and identity tests. Valgrind, ASan and UBSan passed; LSan was explicitly separated. |
| Final production CLI regression | All twelve Go/C++ executable examples passed, 7.987 s. |
| Report and launcher regression | Passed, 9.973 s / 0.003 s; fixed goal IDs/definitions, counts, evidence references and generated documentation checked. |

The first broad run executed all 26 differential matrices and 78 dynamic
failure paths but failed one legacy module-boundary assertion: the current
frontend now accepts ordinary `export` and supplies `Program.Exports` metadata,
where the test previously expected a parser/checker diagnostic. The bridge
now rejects that metadata explicitly until export visibility/public-name
lowering is connected and tested. This keeps export support separate from
the method increment and does not alter frontend export rules. The first
broad run took 73.233 s; its twelve production Go/C++ examples passed in
6.688 s. It is not recorded as a passing full regression.

Previously rejected distinct scalar and enum value-method cases now have
positive differential coverage; rejection tests retain the still-unsupported
defined aggregate, noninteger enum-base and pointer-receiver boundaries.
Nullable scalar, null callback and implicit named-boolean probes follow the
real frontend's diagnostics rather than weakening its type rules.

Tools: Go 1.23.5, GCC 11.4.0, Clang 14.0.0 and Valgrind 3.18.1 on Linux AMD64.
ASan uses `detect_leaks=0`; the separate LSan run is independent leak evidence.
Formatting checks and root `go vet ./...` passed. The nested frontend module
uses its own default Go test vet checks. No new concurrency requires TSan.

No runtime receiver allocation, captured environment, method table or
reference count is introduced. These bounded workload results do not establish
whole-program safety, comparative performance or WCET. Root native emitters,
ownership storage and the retained legacy compiler did not change and their
full suites were not rerun; K3t retains the preceding full-suite evidence.

| Artifact | SHA-256 |
| --- | --- |
| Method KIR | `ea527091a63091ce0b66ee6b44ebbf7df3a096a962ec88a98274f3e74c0b175a` |
| Emitted C++ | `d04732bba598c15bb5e652af7ca0420cb9d3c1ba34c68f3fb8292b8b5d1cdb97` |

Focused reproduction:

```sh
go run ./tools/kinmokusei-bridge -frontend-root <path-to-kinmokusei> -test -run Method
```

The fixed `methods` goal advances from pending to partial on both outputs.
No goal ID, definition or denominator changes. Go is now **2 supported + 21
partial + 21 pending / 44**: **4.5% complete, 52.3% including partial**. C++ is
**2 + 24 + 22 / 48**: **4.2% complete, 54.2% including partial**. The retained
Go-to-Nim catalog remains **29/87 = 33.3%**, **67/87 = 77.0%** respectively.
Pointer/aggregate/generic receivers, bound method values, dynamic interfaces
and public method-set ABIs remain pending within the method goal. See
[scalar value methods](value-methods.md) for the exact usable contract.

### K3w fixed-width source enums

Explicit fixed-width Kinmokusei enums now run through both output targets.
Source checking keeps nominal assignment and conversion rules, while KIR uses
the exact integer representation. Checked enum/member identities are collected
separately from aliases and global constants; member values are validated
eagerly, and explicit initializer expressions are checked against their
resolved values before lowering any function body. Runtime narrowing, shifts,
wraparound and unlisted representable enum values retain Go semantics.

The four-file matrix adds **91 values × 32 paths = 2,912 inputs plus entry**
against independently handwritten Go using actual Go defined integer types.
It covers all eight widths, signed minimum division, constants and masks,
duplicate-valued members, switch defaults, narrow shifts, same-spelled enum
members in separate modules, alias conversions, array copies and updates,
nested record paths, callbacks, nullable callback slots, generic inference and
bounded integer/value-array ranges. Four dynamic failures check zero division,
negative shift and high/negative indices against Go panics and C++ traps.

Nineteen invalid sources test nominal mixing, malformed members, typed
constant overflow and unsupported type families. Metadata checks reject
missing/cross-enum identities, malformed or inconsistent resolved values and
cyclic representations. Repeated lowering and source relocation preserve
checked AST and serialized KIR identity. The imported two-file component at
`examples/components/enums/main.km` prints 42 through the production CLI on
both targets, without a handwritten entry driver.

| Verification | Executed result |
| --- | --- |
| Initial differential and four failure paths | Passed, 3.413 s; generated Go and C++ O0/O2 match handwritten Go; Valgrind, ASan and UBSan passed. |
| Standalone LSan | Passed separately, 0.954 s; non-PIE instrumentation first detected the intentional 32-byte leak with expected exit 23. |
| First full direct frontend regression | Passed, 69.358 s: 25 matrices, 88,787 inputs plus 25 entries, 70 dynamic failure paths, rejection and identity tests; LSan explicitly separated. |
| First production CLI regression | All eleven Go/C++ executable examples passed, 6.079 s. |
| Final direct frontend regression after initializer consistency checks | Passed, 68.837 s: all 25 matrices, 88,787 inputs plus 25 entries, 70 dynamic failures, nineteen enum rejection cases and metadata/identity checks. Valgrind, ASan and UBSan passed; standalone LSan remained explicitly separated. |
| Final production CLI regression | All eleven Go/C++ executable examples passed, 6.084 s. |
| Report and launcher regression | Passed, 8.364 s / 0.003 s; fixed goal identities, denominators, evidence references and generated progress document checked. |

During boundary validation, duplicate-valued switch cases were rejected by
KIR validation rather than the frontend diagnostic stage; the test asserts
the actual duplicate-constant diagnostic. Additional initializer probes using
typed underlying integer constants were rejected by the frontend's nominal
assignment rules and are not advertised as valid enum initializers. The
positive matrix uses accepted source syntax; no checker rule was weakened.

Tools: Go 1.23.5, GCC 11.4.0, Clang 14.0.0 and Valgrind 3.18.1 on Linux AMD64.
ASan uses `detect_leaks=0`; only the separate LSan run supplies LSan evidence.
Changed Go files pass formatting checks; root `go vet ./...` passed. The
nested frontend module has its own default Go test vet checks. Sequential
value lowering adds no concurrency requiring a TSan workload.

No runtime enum allocation, reference count, descriptor or membership check is
added. These bounded memory-tool results are not a proof for every program or
a performance/WCET claim. Root emitters, ownership storage and the legacy
compiler were unchanged and their full suites were not rerun; K3t retains
their preceding full-suite evidence.

| Artifact | SHA-256 |
| --- | --- |
| Enum KIR | `438b551007e7ba2052747f38d1b1ce06a4fc5e05f25541d319e1839d36b3332b` |
| Emitted C++ | `5766dabf1de9e715a26495dfb172e21124c5c7a7775569dc14532b0f8b8d650e` |

Final initializer validation leaves both artifact digests identical to the
separately LSan-instrumented workload.

Focused reproduction:

```sh
go run ./tools/kinmokusei-bridge -frontend-root <path-to-kinmokusei> -test -run Enum
```

This broadens the existing partial named-types goal. Go remains **2/44 = 4.5%**
complete, **22/44 = 50.0%** including partial; C++ remains **2/48 = 4.2%**
complete, **25/48 = 52.1%** including partial. Retained Go-to-Nim remains
**29/87 = 33.3%**, **67/87 = 77.0%** respectively. Default machine-width enums,
methods, reflection and external nominal APIs remain unconnected. Source
`export` and the composed KIR-to-Go-to-Nim-to-C route are not implemented by
this increment. See [fixed-width enums](fixed-width-enums.md) for the usable
contract and representation boundary.

### K3v shared compile-time constants

Top-level fixed-width integer and boolean constants now lower through checked
relative imports to both KIR outputs. The adapter separates value constants
from const arrows, eagerly checks all value initializers, resolves dependencies
by declaration identity and caches typed results before any function body is
lowered. This preserves width, module/local name separation and generic/helper
scope independence. No runtime global slot, initializer or ownership wrapper
is introduced; mutable globals and runtime-initialized global const values
still produce diagnostics, including unused initializers.

The four-file matrix adds **91 values × 24 paths = 2,184 inputs plus entry**
against independent handwritten Go. All eight integer widths, boolean gates,
min/max folding, wide untyped intermediates, shifts, masks, local shadowing,
same-named dependency constants, generic inference, callbacks, arrays/records,
switches and loops are exercised. Four dynamic paths independently compare
Go panic and C++ O0/O2 traps. Fourteen invalid sources and separate metadata
tests cover unsupported storage/initialization, exact overflow, missing
identities, cycles and the 128/129 active-resolution boundary. Repeated
lowering and relocation preserve checked AST and serialized KIR identity.

The two-file `examples/components/constants/main.km` uses imported settings
from a component and prints 42 through both production CLI targets.

| Verification | Executed result |
| --- | --- |
| New differential and four failure paths | Passed, 3.000 s first selection; generated Go/C++ agree with handwritten Go. C++ O0/O2, Valgrind, ASan and UBSan passed. |
| Standalone LSan | Passed separately, 1.110 s package time; non-PIE instrumentation first detected a deliberate 32-byte leak with expected exit 23. |
| Full direct frontend regression | Passed, 70.161 s: 24 matrices, 85,875 inputs plus 24 entry probes, 66 dynamic failure paths, rejection and identity tests. Standalone LSan was explicitly separated. |
| Production CLI regression | All ten Go/C++ executable examples passed, 5.870 s. |
| Report and launcher regression | Passed, 8.900 s / 0.003 s. |

Changed Go files pass formatting checks; `go vet ./...` passed for the root
module. The separate frontend module is covered by its default Go test vet
checks, not by the root vet command.

The intermediate-overflow negative test initially expected the frontend to
reject `(int8(127)+int8(1))-int8(1)`. The checked bridge correctly rejected the
intermediate 128 instead; the test now asserts that precise overflow diagnostic
without changing its source or allowing the expression. The shared exact
constant evaluator's eight-width handwritten-Go rejection comparisons also
passed in the frontend regression.

Tools: Go 1.23.5, GCC 11.4.0, Clang 14.0.0 and Valgrind 3.18.1 on Linux AMD64.
ASan uses `detect_leaks=0`; only the separate LSan run supplies LSan evidence.
The new pass applies to the bounded constant workload, not every possible
program or a performance/WCET guarantee. Root native emitters, ownership
storage and the legacy compiler did not change and were not rerun; K3t retains
their preceding full-suite evidence.

| Artifact | SHA-256 |
| --- | --- |
| Shared-constant KIR | `93b124a1d41eb675d4f6ba1f9bd8a2baf493fc757dc74f0fdeeb87869c81c4e3` |
| Emitted C++ | `e6a4ca29f95a01efb4cd610f82fdbdd602c126078767b739634eb7dface0bf36` |

Focused reproduction:

```sh
go run ./tools/kinmokusei-bridge -frontend-root <path-to-kinmokusei> -test -run GlobalConstant
```

This broadens existing partial constant/module goals without changing catalog
IDs, definitions or denominators. Go remains **2/44 = 4.5%** complete and
**22/44 = 50.0%** including partial; C++ remains **2/48 = 4.2%** complete and
**25/48 = 52.1%** including partial. Retained Go-to-Nim remains **29/87 = 33.3%**
complete and **67/87 = 77.0%** including partial. Explicit export visibility is
not part of this increment.

### K3u relative source module linkage

The bridge now admits checked relative named Kinmokusei imports. The existing
frontend loads, links and scope-checks the graph before KIR lowering; the bridge
does not reinterpret source text, infer visibility from target naming, or
modify the checked AST. Imported value aliases, generic constraints/functions,
capture-free arrows and callback references reach both ordinary Go and C++.
Entry selection additionally requires a declaration in a requested root file;
a dependency cannot accidentally supply the program entry.

The five-file differential fixture compares **91 values × 16 paths = 1,456
inputs plus entry** against independent handwritten Go. It covers all eight
integer widths and bool specializations, duplicate dependency helper/alias
names, diamond imports, imported props/callbacks and generic array transforms.
Eleven concrete specializations are asserted: nine `Id` types, one `Map` and
one `Clamp`; repeated `Id<int64>` calls through the graph share one instance.
Four additional dynamic paths compare handwritten/generated Go panic with
C++ O0/O2 traps. Twelve rejected module graphs cover missing/duplicate bindings,
cycles, transitive/unimported names, dependency-only entry, globals/captures,
missing files and the separate unconnected source/C ABI export forms. Missing
checked import metadata is also rejected. Whole-tree relocation and repeated
lowering retain identical serialized KIR without AST mutation.

The public three-file `examples/components/modules/main.km` runs through the
production executable CLI and prints 42 on both targets. This uses the current
frontend's selectively importable declarations without an `export` marker.
It is not explicit export visibility, a Go package API, a C++ header/module
interface, or a C ABI export. Unsupported declarations in loaded dependencies
remain errors; they are not discarded as dead code to make an import work.

| Verification | Executed result |
| --- | --- |
| New source differential | Handwritten Go = KIR Go = C++ O0/O2; Valgrind, ASan and UBSan passed. First selection including four failure paths: 3.460 s. |
| Standalone LSan | Passed in a separate compatible non-PIE run, 1.044 s package time. Positive control detected 32 deliberately leaked bytes with expected exit 23. |
| Full direct frontend regression | Passed, 70.448 s: 23 matrices, 83,691 inputs plus 23 entry probes, 62 dynamic failure paths, and rejection/identity tests. Standalone LSan explicitly separated. |
| Production CLI regression | All nine Go/C++ examples passed, 6.912 s. |
| Report and launcher regression | Passed, 6.695 s / 0.003 s after regenerating the progress document. |

`go vet ./...` passed, and changed Go files pass formatting checks. The root
vet invocation excludes the separate frontend integration module; its normal
Go test invocation supplies that module's default vet checks.

The source/C ABI distinction test initially used an ABI symbol identical to its
source function name and hit the frontend's generated-name collision check.
Using a distinct ABI name lets the test reach the intended unsupported-C-ABI
boundary; the diagnostic assertion was retained. No semantic oracle result
was changed. Tests used Go 1.23.5, GCC 11.4.0, Clang 14.0.0 and Valgrind 3.18.1
on Linux AMD64. ASan uses `detect_leaks=0` and is not leak-check evidence; the
separate LSan positive control remains mandatory.

| Artifact | SHA-256 |
| --- | --- |
| Linked source KIR | `d93946831013e5add709a547cf058c4f70befdb8232a9b33df05db9b01ba80d3` |
| Emitted C++ | `827efa6f5d524996e3b108c9908dd2ab630e1363d7f6b8cec142c08c64387f1f` |

Focused reproduction:

```sh
go run ./tools/kinmokusei-bridge -frontend-root <path-to-kinmokusei> -test -run Module
```

No runtime ownership or native emitter implementation changed in this batch.
The legacy compiler/root KIR suites were not rerun; their preceding full-tree
results remain in K3t. Native memory-tool success does not establish universal
memory safety, module initialization semantics, or a performance/WCET bound.

The fixed `source-module-imports` goal advances from pending to partial on both
targets. Go remains **2/44 = 4.5%** complete, now **22/44 = 50.0%** including
partial; C++ remains **2/48 = 4.2%**, now **25/48 = 52.1%** including partial.
The retained Go-to-Nim metric stays **29/87 = 33.3%** complete and **67/87 =
77.0%** including partial. Goal IDs, definitions and denominators are unchanged.

### K3t generic aliases and integer minmax

Checked generic transparent aliases now compose props, fixed arrays, callbacks,
nullable callbacks and structural generic inference. Fixed-width integer
`min`/`max` is connected through exact constant folding and a validated KIR
operation to Go and C++. The public typed-props example combines both features
and runs through the production executable CLI on both outputs.

The independent source matrices add **2,912 + 3,640 = 6,552 inputs**, with two
entry probes and eight separate handwritten/generated-Go panic versus C++
O0/O2 trap paths. The native-effect matrix adds 480 inputs plus entry; six
independent pre-trap traces check eager nested-call ordering. Metadata tests
reject missing expansions, wrong identity/arity, malformed outer types and
cyclic or over-128-level alias metadata. Unsupported source cases return no
partial module. The owner workload repeats two scalar helper allocations and
automatic releases per result for 1,024 results.

Verification uses Go 1.23.5, GCC 11.4.0, Clang 14.0.0 and Valgrind 3.18.1 on
Linux AMD64. New source and native workloads passed O0/O2, Valgrind, ASan
(`detect_leaks=0`) and UBSan; native workloads also passed Clang O2. Separate
non-PIE standalone LSan runs passed for all four workloads, after each detected
a deliberate 32-byte leak with exit 23. The source LSan selection passed in
3.818 s and the native selection in 8.886 s. These times describe test runs,
not performance benchmarks or generated-program deadlines.

The full frontend package passed in 138.446 s (22 source matrices: 82,235
inputs plus 22 entry probes, and 55 dynamic failure paths). Its initial CLI
package failed because the new example used `type` instead of the frontend's
transparent `alias` spelling; after correction all eight CLI cases passed in
8.717 s. Added alias-metadata, array-evaluation and negative-source tests
passed in a separate final targeted selection. The native min/max selection
passed in 28.394 s. A final dedicated array-constantness fixture passed three
additional len/cap/range panic/trap comparisons in 1.372 s, bringing the source
failure inventory to 58; these three cases were not part of the earlier full
frontend invocation.

The broad root invocation `go test -count=1 -timeout 30m ./...` passed:
legacy compiler 688.451 s, ownership 34.662 s, KIR 286.184 s, report tools
23.942 s and bridge launcher 0.004 s. A final report/launcher rerun passed in
12.577 s / 0.005 s. `go vet ./...` passed and formatting checks were clean.
The root and frontend full runs explicitly separated standalone LSan; the
four new LSan workloads have the independent pass evidence above. The later
native-effect/metadata additions were covered by the targeted selections,
not retroactively counted as part of an earlier full invocation.

The differential oracle initially exposed loss of a typed integer constant
in generated Go: `uint8(1) << 8` acquired a wider context and produced the wrong
minimum. Go emission now preserves concrete constant types. C++ min/max now
uses explicitly fixed-width candidate slots, avoiding literal-driven signedness
and narrowing differences. Invalid constant-index failure fixtures and the
unconnected slice-literal-to-fixed-array conversion were corrected to test
dynamic failures and existing typed array values; unsupported conversion
remains a rejection case. No oracle expected result was relaxed.

| Artifact | KIR SHA-256 | C++ SHA-256 |
| --- | --- | --- |
| Generic aliases | `8f31b5d6036c17d0471bfa3b99101b6677ab8662c7a8138e25cb747d1328ad0b` | `900619e059147db3fe75c29b6d9128fb68e84af1ade9c4140854b3da1510d7e6` |
| Integer min/max | `f04c11237bb5238114e00b0d214085dcdb3f5678910b096da1d7c8522c268e69` | `305725d58904b6a695a526d2179aeac583c0d42f1e7086a1adb01a2250611d15` |
| Native min/max effects | `8322b9371fd55d8f4eca292beee5d93ec7c6847db61f28c44f59ce6f231c0ede` | `40cdbade3433814207f7e5c7b4b9fa92e71f38dbcb0df51ebc23b9245ef70563` |

Reproduce the new source and native selections with the development launcher
and the root test runner:

```sh
go run ./tools/kinmokusei-bridge -frontend-root <path-to-kinmokusei> \
  -test -run 'GenericAlias|MinMax|TypedProps'
go test ./kir -count=1 -run MinMax -v
```

Aliases add no boxes and min/max adds no heap-backed argument storage. This
does not prove general memory safety, competitive execution speed, bounded
stack/copy costs or WCET. The fixed capability totals are unchanged: Go 2/44
complete, 21/44 including partial; C++ 2/48 complete, 24/48 including partial.
The retained Go-to-Nim path stays at 29/87 complete, 67/87 including partial;
composed KIR-to-Go-to-Nim-to-C remains a separate connection milestone.

### K3s source generic functions

Checked Kinmokusei generic functions now reach both KIR outputs by concrete
specialization. Explicit, partial-explicit and supported inferred calls compose
scalars, arrays, props, callbacks, void helpers and same-type recursion. Frontend
`comparable` and source type-set constraints retain their diagnostics; all
eight integer widths use existing KIR arithmetic after specialization. Strict
value `===`/`!==` spellings normalize without modifying the checked AST.
The public `examples/components/generic-props.km` prints `42` through both
production executable emitters.

Instances are cached by checked declaration identity and concrete KIR types.
Queued bodies retain separate type and local-function environments, so repeated
specialization cannot bind an arrow to another instance's helper. Unused generic
declarations have no emitted instance, not an implied backend support claim for
their bodies. The source route emits ordinary concrete Go/C++ functions;
constructed-KIR native Go generics/C++ templates remain a separate retained
facility. There is no new runtime dictionary, value box or manual memory API.

Generic aliases/nominal types/methods, open generic APIs across imports, general
constraint-dependent inference, owner-bearing/captured environments, variadics
and unsupported value families remain unconnected. Compiler guards reject more
than 256 instances, oversized encoded concrete type arguments and type-changing
recursion encountered during instance discovery. These are not generated-program memory/WCET bounds.
The inspected frontend rejected an untyped runtime shift as the argument to
an explicitly fixed-width generic call; the independent failure fixture uses
a typed shifted operand rather than bypassing the diagnostic.

Executed on 2026-09-11 with Go 1.23.5, GCC 11.4.0, Clang 14.0.0 and Valgrind
3.18.1 on Linux AMD64:

| Check | Result |
| --- | --- |
| Source generic differential | Pass: 91 boundary/seeded values × 40 paths = 3,640 inputs plus entry against independently handwritten Go, through generated Go and C++ O0/O2; Valgrind, ASan and UBSan pass. Covers eight-width arithmetic, signed division overflow, wide shifts, copied arrays/props, callbacks, forwarding, recursion and local-helper isolation. |
| Failures and rejected sources | Pass: four handwritten/generated-Go panic and C++ O0/O2 trap paths; fourteen rejected sources cover constraints, overflow, type mismatch, unsupported types/aliases/variadics/captures, generic entry, machine-width defaults and type-changing recursion. |
| Identity and compiler bounds | Pass: source relocation, repeated lowering without AST mutation, same-instance reuse and exact 256/257 instance boundary. The final limit-test rerun also rejects oversized encoded type arguments; 0.020 s. |
| Standalone LSan | Pass, 1.053 s package time. The positive control first detected 32 deliberately leaked bytes with expected exit 23. |
| Full direct frontend module | Pass: twenty differential matrices, 75,683 inputs plus twenty entries and forty-seven panic/trap paths, plus rejection/identity checks; 60.403 s. |
| Full production bridge command tests | Pass: seven public component examples compile/run on both outputs and print 42; 5.040 s. |
| Root KIR regression | Pass, 134.593 s, with standalone LSan separated. No native KIR/runtime implementation was changed by this increment. |
| Root launcher regression | Pass, 0.003 s. |
| Root reporting regression | Final pass, 7.582 s. The first run correctly exposed a stale assertion that generics must remain backend-only; the test now requires partial source/backend status. Fixed goal fingerprints, denominators and generated-report checks are unchanged. |
| Static checks | `go vet ./...` passed; `gofmt -l` reported no unformatted files in the changed packages. |

The root regression selected `./kir`, `./tools/coverage-report` and
`./tools/kinmokusei-bridge`, with `GO_TO_NIM_SKIP_LSAN=1`, `-count=1` and
`-timeout=15m`. The reporting package was rerun after its assertion update.
The separate bridge `-test` gate ran its whole module. The legacy compiler and
ownership packages were not rerun in this frontend-only increment; their last
full-root evidence remains K3r. This is not a new full-repository pass claim.
The new source workload's LSan run was separate and positive-control checked;
ASan leak detection was disabled and does not substitute for LSan. Older LSan
skips are not new passes. Package elapsed times include concurrent work and a
reused task-local build cache, not a performance benchmark.

Artifact digests before native test-driver attachment:

| Workload | KIR SHA-256 | Generated C++ SHA-256 |
| --- | --- | --- |
| Source generic functions | `75bd9d81179fb3ce7f84f6715b549699cac78f13a04284f63d6570d3cade4d8f` | `ee427d6cbd385c7231c793e7a1b0da20621df59b4c7c09d8de5b00b0a396dcc5` |

The portable-generics goal moves from backend-only to **partial source
availability**, while retaining partial backend status. Version-1 rates remain
Go **2 complete + 19 partial + 23 pending / 44** (**4.5% complete; 47.7%
including partial**) and C++ **2 + 22 + 24 / 48** (**4.2%; 50.0%**).
Retained Go-to-Nim remains **29/87 = 33.3%** complete and **67/87 = 77.0%**
including partial. No goal IDs, definitions or denominators changed.
KIR -> Go -> Nim -> C remains required but unconnected; this increment does
not alter that route or establish native runtime performance/embedded bounds.

### K3r optional callbacks

Concrete nullable callbacks are connected from checked Kinmokusei source through
KIR to Go and C++. They can be passed, returned, installed, cleared and stored
in copied props or fixed arrays. Explicit null guards use the frontend's flow
checks. The public `examples/components/optional-callback.km` compiles through
both production executable emitters and prints `42`.

KIR adds typed `function-nil` and once-only `function-isnil` operations and allows
recursive zero initialization of callable storage. Go uses native nil functions;
C++ uses typed null `noexcept` pointers without a box, reference counter or
capture allocation. Source uninitialized nonnullable declarations remain checked
separately. General nullable values, captures, function equality, foreign
callback ABIs and the old checked-Go adapter connection remain unimplemented.
The inspected frontend does not narrow a nullable call on the RHS of `||`;
the public example uses an explicit early-return guard instead of bypassing it.

Pre-trap comparison initially found a real argument-lowering mismatch: for
`f(probe(1)/probe(0), later())`, generated C++ divided before executing `later`,
whereas handwritten Go executed the ordered calls before the division panic.
The C++ emitter now stages nested calls across concrete value arguments, then
evaluates the remaining expressions. Direct and indirect calls share this
lowering; logical RHSs stay conditional and nested invocations keep their own
failure boundaries. The independent Go oracle was retained. A nil raw-KIR call
panics in Go and traps safely in C++; recovery/unwind equivalence is not claimed.

Executed on 2026-09-11 with Go 1.23.5, GCC 11.4.0, Clang 14.0.0 and Valgrind
3.18.1 on Linux AMD64:

| Check | Result |
| --- | --- |
| Source optional-callback differential | Pass: 91 boundary/seeded values × 20 paths = 1,820 inputs plus entry against independently handwritten Go, through generated Go and C++ O0/O2; Valgrind, ASan and UBSan pass. |
| Source boundaries | Pass: four panic/trap paths, eight rejected sources, relocated KIR identity and the public example on both executable targets. |
| Final nullable-source check | Pass after covering both strict and ordinary null-comparison spellings: 4.651 s integration and 0.865 s CLI package time, including O0/O2, Valgrind, ASan and UBSan; KIR/C++ digests unchanged from the separate LSan run. |
| Native optional-callback effects | Pass: 80 seeds × 6 paths = 480 inputs plus entry; result, rolling trace and call count match handwritten Go at GCC O0/O2 and Clang O2; Valgrind, ASan and UBSan pass. |
| Pre-trap order | Pass: ten independent Go/C++ O0/O2 traces covering nil calls, direct/nested calls, divide-by-zero, negative shifts, invalid indexing and short-circuit boundaries. The existing five callback-storage failure traces also pass after sharing their harness. |
| KIR nil validation and identity | Pass: malformed nil operations, function/aggregate comparison and foreign ABI rejection; scalar/aggregate zero initialization for ten callable result types, explicit nil/reference checks and unchanged serialized IR across both executable emitters. |
| Hosted owner cleanup | Pass: 1,024 calls through a guarded callback, each returning 42; GCC O0/O2, Clang O2, Valgrind, ASan and UBSan. Generated Go independently returns 42. |
| Source standalone LSan | Pass, 2.340 s package time; positive control detected 32 deliberately leaked bytes with expected exit 23 before testing generated code. |
| Native effects and hosted-guard standalone LSan | Both pass, 3.247 s combined package time; each workload first passed the 32-byte positive-control leak check with exit 23. |
| Full direct frontend module | Pass: nineteen matrices, 72,043 inputs plus nineteen entries and forty-three runtime failure paths, plus rejection/relocation checks; 115.100 s. |
| Full production bridge command tests | Pass: six examples compile/run on both targets and print 42; 11.430 s. |
| Full root regression: compiler | Pass, 660.850 s; includes the retained Go-to-Nim path, not a newly composed KIR-to-C pipeline. |
| Full root regression: ownership | Pass, 46.164 s. |
| Full root regression: KIR | Pass, 259.860 s. |
| Full root regression: reporting and launcher | Pass, 34.871 s and 0.006 s; generated checklist and unchanged goal fingerprints agree. |
| Static checks | `go vet ./...` passed; `gofmt -l` reported no unformatted files in the changed packages. |

The full root gate was `GO_TO_NIM_SKIP_LSAN=1 go test ./... -count=1
-timeout=15m`; the separate bridge `-test` gate used the same LSan separation.
All three new LSan workloads were run separately with positive controls.
ASan leak detection remained disabled and is not substituted for LSan.
Older LSan skips in the full batch are not new pass claims. Elapsed package
times include concurrent test work and a reused task-local build cache; they
are not compiler/runtime performance benchmarks. Temporary artifacts and that
cache are disposable rather than evidence archives.

New differential artifact digests, before appending native test drivers:

| Workload | KIR SHA-256 | Generated C++ SHA-256 |
| --- | --- | --- |
| Source optional callbacks | `86579072d5684b04b713b2ad2bccc0ecd6fa262c49e346ead3a05a65093ad164` | `fa208800e7cb3805cd0ca6b14c5fcfee49442d807f61c4f9187fe8d49e08c37c` |
| Native optional-callback effects | `74b207ebf416104bac0b0262b842482fc54e3585be09198ce07cc753aa16ca34` | `e11715602037346afcebb4386ebec7a0133d3b2c5aa42d52fd8216ead8c1e2f5` |

Fixed version-1 rates are unchanged: Go **2 complete + 19 partial + 23 pending
/ 44**, **4.5% complete; 47.7% including partial**; C++ **2 + 22 + 24 / 48**,
**4.2% complete; 50.0% including partial**. Retained Go-to-Nim remains
**29/87 = 33.3%** complete and **67/87 = 77.0%** including partial. Nullable
callbacks extend the existing function/storage goals, not general pointer
support; no IDs, goal definitions or denominators changed.

Output priority is C++ and Go together, with C++ slightly preferred, followed
by required KIR -> Go -> existing Go-to-Nim -> Nim -> C integration. That
composed C route remains planned; optional Nim-backed JS is not a release gate.
Safety instrumentation and result agreement do not establish C++ runtime
performance parity, deterministic work limits, target stack bounds or WCET.

### K3q callback fields and fixed arrays

Capture-free callbacks now compose as fields/elements of structural value
records and fixed arrays on both KIR targets and through the checked
Kinmokusei adapter. The implementation reuses checked construction, field/index
paths, assignment, range snapshots and indirect invocation. Copies preserve
independent callback slots; calls through returned temporary containers copy
out the selected function value rather than exposing a dangling reference.
The public `examples/components/callback-props.km` prints `42` through both
production executable emitters, with no handwritten driver.

Recursive storage rules require initialization of concrete callback-bearing
declarations and reject function-bearing equality, including empty callback
arrays. C++ does not emit a default comparison operator for such records.
Callback-free record/array zero/equality behavior is retained. There is no
capture allocation, reference-counted callable box or manual release API.
Captures, nullable callbacks, foreign callback/layout contracts and the older
checked-Go adapter's connection remain separate work.

Executed on 2026-09-11 with Go 1.23.5, GCC 11.4.0, Clang 14.0.0 and Valgrind
3.18.1 on Linux AMD64:

| Check | Result |
| --- | --- |
| Source callback-storage differential | Pass: 91 boundary/seeded values × 24 paths = 2,184 inputs plus entry against independently handwritten Go, through generated Go and C++ O0/O2; Valgrind, ASan and UBSan pass. |
| Source boundaries and failures | Pass: four panic/trap paths, eight rejected sources and unchanged relocated KIR. The two former function-field/array rejections are now covered by positive storage tests; six other function-value rejections remain. |
| Native stored-callback effects | Pass: 80 seeds × 8 paths = 640 inputs plus entry; result, rolling trace and call count match handwritten Go at GCC O0/O2 and Clang O2, plus Valgrind, ASan and UBSan. |
| Pre-trap evaluation order | Pass: five independent-Go/C++ O0/O2 traces for failed stored-callee selection, array/mixed assignment and returned temporary roots. Failed selection does not execute actuals; assignment retains RHS effects before failing the store. |
| Hosted callback-body cleanup | Pass: 1,024 calls through nested callback storage, each returning 42; GCC O0/O2, Clang O2, Valgrind, ASan and UBSan. Generated Go independently returns 42. |
| KIR storage and identity | Pass: recursive comparability/initialization, ordinary value regression, malformed construction, foreign ABI rejection and nonmutating executable symbol remapping. |
| Source standalone LSan | Pass, 2.401 s package time; the positive control first detected 32 deliberately leaked bytes with expected exit 23. |
| Native effects and hosted-body standalone LSan | Both pass, 4.601 s combined package time; each workload first passed the 32-byte positive-control leak check with exit 23. |
| Full direct frontend module | Pass: eighteen matrices, 70,223 inputs plus eighteen entries and thirty-nine runtime failure paths, plus rejection/relocation checks; 79.776 s. |
| Full production bridge command tests | Pass: five component-style examples compile/run on both targets and print 42; 7.019 s. |
| Full root regression: compiler | Pass, 540.389 s. |
| Full root regression: ownership | Pass, 32.803 s. |
| Full root regression: KIR | Pass, 183.077 s. |
| Full root regression: reporting and launcher | Pass, 25.467 s and 0.005 s; generated checklist and unchanged goal fingerprints agree. |
| Root static checks | `go vet ./...` passed; `gofmt -l` reported no unformatted files in the changed packages. |

The full root command was `GO_TO_NIM_SKIP_LSAN=1 go test ./... -count=1
-timeout=15m`; the separate bridge `-test` gate used the same LSan separation.
All three new LSan workloads were run separately in a compatible environment
with positive controls. ASan leak detection remained disabled and is not
substituted for LSan. Older workload LSan skips in the full batch are not new
pass claims. No external frontend checkout changes or dependency downloads
were needed. Test-owned temporary binaries/caches are disposable, not evidence
archives.

New differential artifact digests, before appending native test drivers:

| Workload | KIR SHA-256 | Generated C++ SHA-256 |
| --- | --- | --- |
| Source callback storage | `94560d2c64efb56a768adf804bf762e500b80190296d3abe2d27ea8319f799a1` | `320909bf3c3330e804409eeed36488343156953f474140d8121479ea2831c872` |
| Native stored-callback effects | `72e9788ce151e03573f86962748816c18b289f2031995a59e3ecaab83695ea76` | `09bb08cb58722c8df73e5cad329360b18a83fdbef79d7ad3b52b1fea65327c6e` |

This expands the usable scope of existing array, aggregate and function-value
partial goals. Version-1 rates remain Go **2 complete + 19 partial + 23 pending
/ 44**, **4.5% complete; 47.7% including partial**, and C++ **2 + 22 + 24 / 48**,
**4.2% complete; 50.0% including partial**. Retained Go-to-Nim remains
**29/87 = 33.3%** complete and **67/87 = 77.0%** including partial. Goal IDs,
definitions and denominators did not change. Neither these checklist rates nor
the larger workload count measure arbitrary program compatibility, runtime
speed, stack bounds or WCET.

### K3p capture-free function values

The checked Kinmokusei adapter now connects concrete first-class function
values to both KIR outputs. Callbacks can be passed, returned, selected,
aliased and reassigned in local slots. Capture-free anonymous expression/block
arrows and higher-order calls compose with existing value records, arrays,
loops, recursion and void helpers. The public `examples/components/callbacks.km`
passes a component to `Render`; production bridge output compiles and prints
`42` on both targets without a handwritten driver.

KIR `function-ref` and `indirect-call` carry validated canonical signatures.
C++ uses exact nonthrowing function pointers without a callable box or capture
allocation. It snapshots the callee before once-only left-to-right actuals;
unknown indirect effects propagate to enclosing calls and operations. Captures,
nullable/zero functions, callable fields/arrays, generic/variadic and foreign
ABI callbacks remain rejected. Body-local hosted owners still use automatic
release; this is not source ownership or kenbi integration.

Executed on 2026-09-11 with Go 1.23.5, GCC 11.4.0, Clang 14.0.0 and Valgrind
3.18.1 on Linux AMD64:

| Check | Result |
| --- | --- |
| Source callable differential | Pass: 91 boundary/seeded values × 24 paths = 2,184 inputs plus entry, independently handwritten Go versus generated Go and C++ O0/O2; Valgrind, ASan and UBSan pass. |
| Source boundaries and failures | Pass: four panic/trap paths, eight rejected sources and unchanged KIR under relocation. Earlier arrow rejection cases now accepted as function values were replaced by positive coverage, not counted as still rejected. |
| Native callback effects | Pass: 80 seeds × 6 paths = 480 inputs plus entry; result, rolling trace and call count match handwritten Go at GCC O0/O2 and Clang O2, plus Valgrind, ASan and UBSan. |
| Hosted callback-body owners | Pass: 1,024 calls, each returning 42, at GCC O0/O2 and Clang O2, plus Valgrind, ASan and UBSan. Generated Go independently prints 42. |
| KIR schema/identity checks | Pass: canonical/concrete signatures, actual widths, invalid references, ABI/storage restrictions, initialized slots, effect/type traversal and nonmutating executable symbol remapping. |
| Source standalone LSan | Pass, 1.086 s package time; positive control detected 32 deliberately leaked bytes with expected exit 23. |
| Native-effects and hosted-body standalone LSan | Both pass, 3.320 s combined package time; each workload first detected the 32-byte positive-control leak with exit 23. |
| Full direct frontend module | Pass: seventeen matrices, 68,039 inputs plus seventeen entries, thirty-five runtime failure paths and rejection/relocation checks; 75.968 s. |
| Full production bridge command tests | Pass: four public component-style workloads compile/run on both targets and print 42; 5.327 s. |
| Full root regression: compiler | Pass, 547.218 s. |
| Full root regression: ownership | Pass, 34.041 s. |
| Full root regression: KIR | Pass, 164.011 s. |
| Full root regression: reporting and launcher | Pass, 25.805 s and 0.006 s; versioned goal fingerprints and generated checklist agree. |
| Root static checks | `go vet ./...` passed; `gofmt -l` reported no unformatted files in the changed packages. |

The full root batch used `GO_TO_NIM_SKIP_LSAN=1 go test ./... -count=1
-timeout=15m`; the separate integration batch used the development bridge's
`-test` gate with the same LSan separation. All new LSan workloads were then
run in a compatible environment with positive controls. ASan used leak
detection disabled; it is not counted as LSan evidence. Old workload LSan skips
remain skips for this full batch, with their earlier evidence retained below.

New differential artifact digests (before appending native test drivers):

| Workload | KIR SHA-256 | Generated C++ SHA-256 |
| --- | --- | --- |
| Source function values | `69a9f843736d5405748c0de51fff67b3c3f37a0427878dae6f94f0a4c0bbae50` | `509b034d49303ac779c8e40cd7c0bd7f008586b63e1700b67e7ea3cbd19c4bb5` |
| Native callback effects | `971b824bc65fc81375dcb198d1e59ca7a676669630856522640b21838cbd416a` | `a4b905bbb26dfc54bef55862d2860b3c92abf3c2b9199f6615db1064f3a186a7` |

The fixed version-1 checklist promotes only the function-value/closure goal
from pending to partial on each target. Go is **2 complete + 19 partial + 23
pending / 44**, **4.5% complete; 47.7% including partial**. C++ is **2 + 22 + 24
/ 48**, **4.2% complete; 50.0% including partial**. Goal definitions and
denominators are unchanged. Retained Go-to-Nim remains **29/87 = 33.3%** complete
and **67/87 = 77.0%** including partial. These are planned-goal rates, not the
percentage of arbitrary Go/C++ programs accepted. No runtime performance or
WCET conclusion follows from the test timings or allocation-free callable type.

### K3o mixed record and array value paths

The frontend and both KIR outputs now connect identifier-rooted mixed record
and array paths, including stores, all thirteen integer updates, whole-value
replacement and for clauses. `value-set`/`value-update` retain typed field/index
steps. C++ stages each selector and RHS once before using the checked original
address; mixed reads retain intermediate references and return values, including
from temporary roots. Pointer-based writes, slices/maps, captured/reference
fields and writes through returned temporaries remain rejected.

The production CLI test reads `examples/components/array-props.km`, builds both
generated programs and checks `42`. The `Card` arrow returns updated value props
while the original remains unchanged. No new managed allocation, manual release,
UI renderer, reactive state or normal frontend build/run integration is claimed.

Executed on 2026-09-10 through 2026-09-11 using Go 1.23.5, GCC 11.4.0, Clang 14.0.0 and Valgrind
3.18.1 on Linux AMD64:

| Check | Result |
| --- | --- |
| Source mixed-path differential | Pass: 91 × (8 widths × 13 updates + 12 compositions) = 10,556 inputs plus entry against handwritten Go, through generated Go and C++ O0/O2; Valgrind, ASan and UBSan pass. |
| Source failures and boundaries | Pass: eight panic/trap paths, seven rejected sources and relocation identity. |
| Native mixed-path differential | Pass: 80 × 15 = 1,200 inputs plus entry against handwritten Go; result, state trace and call count match at GCC O0/O2 and Clang O2, plus Valgrind, ASan and UBSan. |
| Pre-trap evaluation traces | Pass: 32 native-Go/C++ O0/O2 cases covering either failing dimension, read/store/all thirteen updates and returned-temporary reads; every base/index/RHS event matches before panic/trap. |
| KIR schema and safety traversal | Pass: invalid/ambiguous paths, widths and updates rejected; hidden allocation, loop ownership, consumption order and transitive effects checked in later selectors; executable remapping preserves input KIR. |
| Source mixed-path standalone LSan | Pass, 4.003 s package time; a 32-byte positive control first detected the deliberate leak with exit 23. |
| Native mixed-path standalone LSan | Pass, 4.464 s package time; a 32-byte positive control first detected the deliberate leak with exit 23. |
| Full direct frontend module | Pass: sixteen matrices, 65,855 inputs plus sixteen entries and thirty-one runtime failure paths, plus rejection/relocation checks; 120.379 s. |
| Full production bridge command tests | Pass: three component-style examples compile/run on both targets and print `42`; 4.167 s. |
| Full root regression: compiler | Pass, 628.708 s. |
| Full root regression: ownership | Pass, 51.136 s. |
| Full root regression: KIR | Pass, 215.124 s. |
| Full root regression: reporting and launcher | Pass, 30.006 s and 0.008 s; generated checklist and unchanged goal fingerprints agree. |
| Additional hosted-owner selector safety | Pass: 1,024 native calls with temporary owned selector storage; GCC O0/O2, Clang O2, Valgrind, ASan and UBSan; 4.806 s package time. Generated Go independently returns `42`. |
| Hosted-owner selector standalone LSan | Pass, 1.608 s package time, after a positive control detected 32 deliberately leaked bytes with exit 23. |
| Root `go vet ./...` | Pass. |

ASan uses `detect_leaks=0:halt_on_error=1`; UBSan disables recovery; standalone
LSan uses non-PIE binaries and `exitcode=23`. The full integration and root runs explicitly
separated LSan; the three compatible targeted runs above establish its new leak
evidence. No missing/skipped tool is counted as a pass. Test times reflect a
shared disposable cache and concurrent verification, not execution-speed or
worst-case latency comparisons. There is no new TSan claim for these sequential
workloads. Temporary artifacts/caches are removed after verification.

The root regression used `GO_TO_NIM_SKIP_LSAN=1 go test ./... -count=1
-timeout=15m`. The hosted-owner selector check was added and executed as an
additional focused test after that regression started; it is not included in
the recorded full-KIR package time. It exercises existing hosted KIR ownership,
not newly connected source-owned props. No exact heap-allocation-count or
whole-process allocation-free claim is inferred from the repeated calls.

Artifact identities before attaching the differential drivers:

| Workload | KIR SHA-256 | C++ SHA-256 |
| --- | --- | --- |
| Source mixed value paths | `599650f780ded1b4e7307d6e9fdcd98bf81ba0cd84cd9b67a5bf77355e395b51` | `aec99a1a06a6c6bd5bd4100e307cac92a4f409c9f7797615d5a9b6ed34bcc469` |
| Native mixed value paths | `59df79e62a0ac0b46a44f73116d4d03e69122632ffec59c67550c284b1f26a77` | `daf0427676ca37f680181ed902f2eb4a9559e568627f6197bb1bd33ee8f94d27` |

The existing record source fixture retains its KIR digest but its generated
C++ now uses mixed-read staging: `sha256:9c22fb6a334c7275061194366946c3f1a2c019ce21e599b085643577081b3425`.
It passed the full source regression; the K3n record preserves the preceding
artifact and LSan history. Two old mixed-path source rejections became positive
tests, leaving nine current record-boundary rejections.

No fixed goal or denominator changed. Complete counts remain Go **2/44 = 4.5%**
and C++ **2/48 = 4.2%**; supported plus partial remains **20/44 = 45.5%** and
**23/48 = 47.9%**. This expands usable arrays/aggregates inside existing partial
goals. Retained Go-to-Nim syntax remains **29/87 = 33.3%** supported and
**67/87 = 77.0%** including partial. See [value paths](value-paths.md) for the
source example and remaining implementation boundaries.

### K3n named value-record props

The direct frontend bridge now accepts structural records and nongeneric
transparent aliases for named props. Record literals, nested field paths,
whole-field replacement, integer updates, array composition, copies and
function/arrow parameters/results lower through validated KIR to native Go/C++
value structs. Construction order is retained independently of canonical layout.
This adds no managed record allocation or manual release operation.

The public `examples/components/record-props.km` example is consumed by
`TestRecordExecutableCLI`, which builds the production bridge, generates both
executable sources, compiles them and checks that each prints `42`. JSX,
callbacks/captures, rendering/state management, source imports and the ordinary
frontend build/run connection remain pending. KIR record zero/equality support
does not imply source availability: the frontend still rejects object equality
and uninitialized source declarations. Mixed field/index stores and native
external record layouts are rejected, including records hidden inside arrays.

Executed on 2026-09-10 using Go 1.23.5, GCC 11.4.0, Clang 14.0.0 and Valgrind
3.18.1 on Linux AMD64:

| Check | Result |
| --- | --- |
| Source record differential | Pass: 91 values × 24 paths = 2,184 inputs plus entry against handwritten Go, through generated Go and C++ O0/O2, Valgrind, ASan and UBSan. |
| Source record boundaries | Pass: four panic/trap paths (division, shift and bounds), eleven rejected sources and relocation identity. |
| Native record sequencing | Pass: 80 values × 8 paths = 640 inputs plus entry against handwritten Go; result, rolling trace and call count match. GCC O0/O2, Clang O2, Valgrind, ASan and UBSan pass. External calls carry scalars, not records. |
| Record schema/value tests | Pass: canonical field layouts, invalid field/path/type rejection, hidden owner/foreign layout boundaries, native zero/equality, both executable backends and unchanged input KIR. |
| Source record standalone LSan | Pass, 2.011 s package time; deliberate 32-byte positive control detected with expected exit 23 before the workload. |
| Native record sequencing standalone LSan | Pass, 10.474 s package time; deliberate 32-byte positive control detected with exit 23 before the workload. |
| Full direct frontend module | Pass: fifteen differential matrices, 55,299 inputs plus fifteen entries, twenty-three runtime failure paths and rejection/relocation gates; 83.268 s. |
| Full production bridge command tests | Pass: fixed-array and named-record component-style examples both print `42` on Go/C++; 3.140 s. |
| Full root regression: compiler | Pass, 656.059 s. |
| Full root regression: ownership | Pass, 45.686 s. |
| Full root regression: KIR | Pass, 172.672 s. |
| Full root regression: reporting and launcher | Pass, 33.548 s and 0.007 s respectively; generated progress and fixed-goal fingerprints agree. |
| Root `go vet ./...` | Pass. |

The root regression was `GO_TO_NIM_SKIP_LSAN=1 go test ./... -count=1
-timeout=15m`; the separate integration module ran through the documented
frontend launcher with `-test`. Full-suite LSan was explicitly separated;
only the two targeted compatible LSan runs above are new LSan pass evidence.
ASan uses `detect_leaks=0:halt_on_error=1`, UBSan disables recovery, and standalone
LSan uses non-PIE binaries with `exitcode=23`. Test processes shared a disposable
batch cache; package times include concurrent verification load and are not
runtime speed comparisons. There is no new TSan claim for these nonconcurrent
workloads. Temporary artifacts/caches are cleaned after verification.

Artifact identities before attaching differential drivers:

| Workload | KIR SHA-256 | C++ SHA-256 |
| --- | --- | --- |
| Source record props | `bd3d1c0e389ea5c510c82c65fbd6b0194550aed33b5889849365774d2a7bbec1` | `609a620e39ed24669f50a6e8c2bfe0760f2a02b44e415aeda807f81887b7a59c` |
| Native record sequencing | `fe46fa3cc93be0213e265cf8cdc0ddd1a1bacafcb295bf43dec730fa562bf3a3` | `efc0248f3b3108957b8fa7c95fdedff36527fe87dba060d03e5233251de063b7` |

Two existing fixed goals, aggregates and named types, move from pending to
partial on both targets. Complete counts remain Go **2/44 = 4.5%** and C++
**2/48 = 4.2%**. Supported plus partial is now **20/44 = 45.5%** and
**23/48 = 47.9%**; no denominator or goal fingerprint changed. Legacy Go-to-Nim
syntax remains **29/87 = 33.3%** supported, **67/87 = 77.0%** including partial.
See [value records](value-records.md) for implementation boundaries and
[function-component groundwork](function-components.md) for the runnable example.

### K3m const-arrow calls and hosted executable output

The direct frontend bridge now lowers capture-free top-level and local const
arrows to ordinary KIR functions. Both outputs accept expression/block bodies,
scalar/array parameters and results, and void helpers. Binding identity and
independent lifted value scopes preserve shadowing and reject captures. This
is function-component writing groundwork, not JSX, named record props,
first-class callbacks, UI rendering or stateful component support.

The development launcher's `-executable` flag now emits a hosted Go/C++ entry
driver for a zero-argument scalar entry. The public
`examples/components/stateless.km` example was generated through that launcher,
compiled and executed for both targets; each printed `42`. Ordinary emission
remains unchanged. Source console imports, void entry points and integration
into the frontend's ordinary build/run commands remain pending.

Executed on 2026-09-10:

| Check | Result |
| --- | --- |
| `TestSourceBridgeArrowDifferential` | Pass: 91 values × 12 paths = 1,092 inputs plus entry against independent handwritten Go; generated Go and C++ agree. GCC O0/O2, Clang O2, Valgrind, ASan and UBSan pass. |
| Arrow boundary and relocation checks | Pass: eight rejected source cases; relocated source retains its KIR identity. |
| Arrow standalone LSan | Pass in a separate compatible run, 1.005 s package time; deliberate 32-byte positive control detected with exit 23 before the workload. |
| Executable entry tests | Pass: bool true/false and all eight integer widths at boundary values, private entry names, nested call remapping, input-KIR preservation and rejected modes. |
| `TestExecutableNativeSafety` | Pass: production C++ executable output at GCC O0/O2 and Clang O2, Valgrind, ASan and UBSan. Separate standalone LSan passes (0.630 s package time) after the 32-byte positive control. |
| Full direct frontend integration module | Pass: 14 differential matrices, 53,115 inputs plus 14 entries, existing nineteen failure-path comparisons and source rejection/relocation checks; 34.694 s. |
| Production bridge command tests | Pass: actual command generation, compilation and execution of both targets, printing `42`; 0.643 s. |
| Full KIR and launcher packages | Pass: 77.286 s and 0.002 s respectively. |
| Full coverage-report package | Pass: 8.313 s; checked-in progress agrees with the versioned catalog. |
| Root `go vet ./...` | Pass. |

The full package runs explicitly separated standalone LSan from other checks;
the two targeted compatible LSan runs above are the evidence for the new
workloads. ASan is not counted as LSan. These scalar/value-array workloads add
no managed capture allocation and do not certify future closure ownership.
Elapsed test times are not runtime performance or worst-case latency evidence.
The legacy compiler and ownership packages were not rerun in this increment;
their previous regression evidence remains recorded below.

The arrow fixture's serialized KIR digest is
`sha256:c2817f549d5ee7ac232be9a23ead5a60eea99d62194c6a07b5b79df6d3edec29`;
its plain generated C++ digest, before attaching the differential driver, is
`sha256:84da8d3fd70b99eb197bdeef810a54efc963f7f87289e2e71f7f451fc2b607ec`.
The preceding thirteen fixtures retained their KIR/C++ digests.

The fixed planned-goal counts remain Go 2/44 supported (4.5%) and C++ 2/48
supported (4.2%); supported plus partial remains 18/44 (40.9%) and 21/48
(43.8%). Direct-function evidence expands, but capture-free direct-call
lowering does not complete the separate first-class function/closure goal.
See [function-component groundwork](function-components.md) for reproduction
commands and the remaining frontend/runtime contract.

### K3l nested array writes and native value-array contracts

The direct frontend and both KIR backends now support multi-level array writes,
all integer compound updates, whole-subarray replacement and nested value
parameters/results. Contiguous reads retain intermediate rows by reference
without exposing escaping references; all index calls run before bounds checks.
Trusted native C++ declarations additionally accept and return fixed-array
values through exactly typed `std::array` signatures. This does not connect
source imports, Go foreign C ABI adapters or kenbi verification.

The new source matrix compares **10,556 inputs + entry** with handwritten Go.
The separately compiled native-library matrix checks **480 inputs + entry**,
including result/state/trace/call-count equality. Both pass Valgrind, ASan,
UBSan and compatible standalone LSan; both LSan positive controls detect the
intentional 32-byte leak with exit 23. Fifteen native pre-trap event tests,
six source panic/trap paths, eighteen header contract compilations, malformed
KIR rejection and source-boundary checks pass. Full direct-frontend regression
passes **52,023 inputs + thirteen entries** and nineteen failure paths in
75.837 s. See [nested-array verification](verification-nested-arrays.md) for
exact workloads, artifact digests, tool versions and retained boundaries.

The version-1 checklist denominator and goal definitions are unchanged:
Go 2/44 complete (4.5%), 18/44 including partial (40.9%); C++ 2/48 complete
(4.2%), 21/48 including partial (43.8%). This expands partial array/foreign
goals; it does not promote them to complete. No speed or WCET claim is made.

Root regression results: ownership **44.593 s**, KIR **162.326 s**, reporting
**32.400 s**, launcher **0.007 s**, all passing. The initial compiler run
reached the default **600-second timeout** during native-safety verification;
it is not recorded as a completed pass. A complete compiler rerun with
`-count=1 -timeout 30m` passed in **538.012 s**. Thus all five root packages
have successful regression results across the two invocations. Additional
inner-index safety/ownership unit tests, `go vet ./...` and the regenerated
catalog consistency checks also pass. Broad runs separate standalone LSan;
the two new matrices have the explicit successful LSan reruns recorded above.

### K3k indexed integer updates and pre-trap evaluation order

Date: 2026-09-09. The direct frontend connects all eleven integer compound
assignments and increment/decrement on identifier-based fixed-array elements.
KIR `array-update` preserves a single index evaluation and a single RHS
evaluation. Go emits native compound assignment. C++ stages both operands,
obtains a checked element reference, and applies the existing wrapping,
division and shift helpers, avoiding C++ signed-overflow and promotion behavior.
Shift counts keep their independent width. No array copy, allocated update
frame or user-controlled release operation is added.

`TestSourceBridgeArrayUpdateDifferential` starts from `array_updates.km` and
compares against independently handwritten `array_updates_oracle.go`:
**27 boundary values + 64 seeded values (9814), across eight integer widths ×
13 operators + eight composition paths = 10,192 inputs**, plus entry.
The oracle uses native Go indexed compound operators, not KIR normalization.
Additional paths cover for initializer/post updates, continue/break, nested
loops, array value parameters/results, same-array RHS reads, constant indices,
maximum uint64 shift counts, function-call operands and mutable elements of
read-only array bindings under the frontend's checked rules.

Five source failure paths check upper/negative bounds, division by zero,
negative dynamic shifts and a failing RHS before access to an invalid
destination. Handwritten/generated Go produce the expected panic category;
C++ O0/O2 traps. Eleven negative-source cases and twelve invalid KIR cases
reject invalid constant indices/counts, overflow, unsupported operators/types,
malformed statements and unsupported targets. Encoding and both emitters must
reject invalid KIR, not merely fail later in the native compiler.

`TestArrayUpdateForeignDifferential` compares a separately compiled C++ library
with handwritten Go over **16 boundary seeds + 64 seeded values (9906), across
13 operators = 1,040 inputs**, plus entry. It checks final state, rolling trace
and call count as well as the result. `TestArrayUpdateFailureEvaluationOrder`
separately checks all thirteen operators with an invalid destination: observable
tags before Go's bounds panic and C++'s trap must show exactly one index event
and, for compound assignments, exactly one subsequent RHS event. Increment and
decrement produce only the index event. Native O0 and O2 are both checked;
a trap alone would not establish that the RHS was evaluated.
These are trusted test-library contracts, not kenbi verification or a source
`import cpp` connection. The failure-event gate checks observable behavior,
not leak freedom of an intentionally terminated process.

Verification: Go 1.23.5, GCC 11.4.0, Clang 14.0.0, Valgrind 3.18.1, Linux AMD64.

| Gate | Actual result |
| --- | --- |
| Full root regression, `go test -count=1 -timeout 30m ./...` | Pass, all five packages: compiler 479.123 s; ownership 30.318 s; KIR 85.809 s; reporting 23.300 s; launcher 0.004 s |
| Full direct-frontend integration | Pass, 41.365 s; twelve matrices: **41,467 inputs + twelve entries**, negative/relocation checks and thirteen source failure paths |
| New source update matrix | Handwritten Go = KIR Go = C++ O0/O2; Valgrind, ASan and UBSan pass; focused integration package 5.271 s including failure/boundary cases |
| New stateful update matrix | Handwritten Go = separately linked C++; GCC O0/O2, Clang O2, Valgrind, ASan and UBSan pass; focused matrix 3.53 s |
| Pre-trap event order | Thirteen handwritten-Go/native comparisons at each of C++ O0/O2; pass, 3.022 s |
| Source updates standalone LSan | Pass, package 1.087 s; positive control detected 32 leaked bytes, expected exit 23 |
| Stateful updates standalone LSan | Pass, package 1.172 s; positive control detected 32 leaked bytes, expected exit 23 |
| `go vet ./...` | Pass |

Broad runs separate LSan with `GO_TO_NIM_SKIP_LSAN=1`; those skips are not passes.
A restricted stateful-update run also skipped because ptrace blocked its
positive control. The compatible non-PIE LSan runs above certify the two new
workloads, not every historical LSan test. ASan uses `detect_leaks=0`; Valgrind
and standalone LSan independently check leaks. Result/tool success and suite
times are not runtime speed, allocation-count, stack or WCET measurements.

Artifacts before native test-driver code is appended:

| Workload | KIR SHA-256 | C++ SHA-256 |
| --- | --- | --- |
| Source array updates | `c65e6b74e24cd88063c35ddf9fe45dedb2e33a1fd98cf15d3237af5be3d5ede4` | `bfd68765a7d5c8109c473f2290943a24b5a1f6c6f9d1846180e885641e839e12` |
| Stateful array updates | `8e128eb371ab3fa08dd7a2c15ba8ef0bc05a607ecb2e6a3e4ed29c718236fb4e` | `ff24f290b73024cdf2b4cd7c1fe8625c4ff71704b5b7f842f571102002b29a80` |

Existing array and scalar artifact digests remain unchanged. The version-1
planned-capability counts also remain unchanged: Go **2 complete + 16 partial
+ 26 pending / 44** (4.5% complete; 40.9% including partial), C++ **2 + 19 + 27 /
48** (4.2%; 43.8%). Indexed updates expand an existing partial array family,
not a new complete family. Nested/non-scalar arrays, general addressable bases,
source zero declarations, C ABI array layouts and checked-Go-to-KIR arrays
remain unconnected. Legacy Go-to-Nim stays at 29/87 supported and 67/87 including
partial; these independent denominators must not be combined.

Focused reproduction from the repository root:

```sh
GO_TO_NIM_SKIP_LSAN=1 go test -count=1 -v ./kir -run '^TestArrayUpdate'
GO_TO_NIM_SKIP_LSAN=1 go run -buildvcs=false ./tools/kinmokusei-bridge \
  -frontend-root <path-to-frontend> -test -run 'ArrayUpdate'
go test -count=1 -v ./kir -run '^TestArrayUpdateForeignDifferential$/LSan'
go run -buildvcs=false ./tools/kinmokusei-bridge \
  -frontend-root <path-to-frontend> -test -run '^TestSourceBridgeArrayUpdateDifferential$/LSan'
```

### K3j fixed-length scalar arrays

Date: 2026-09-09. The direct checked frontend now connects one-dimensional
fixed arrays of bool and signed/unsigned 8/16/32/64-bit integers to KIR and both
Go/C++ emitters. The accepted operations are exact-length literals, value
copies, parameters/results, equality, checked reads/simple element writes,
len/cap and value range. KIR additionally supports zero declarations; the
current frontend requires explicit initializers.

`TestSourceBridgeArrayDifferential` compares independently handwritten Go with
checked Kinmokusei -> KIR -> Go/C++ over **27 boundary values + 64 seeded values
(seed 9813), across 22 paths = 2,002 inputs**, plus an entry probe. Cases cover
all nine element types, empty arrays, copy isolation through calls/assignments,
dynamic signed/unsigned indices, range snapshots under source mutation, fresh
mutable iteration values, required len/cap/range call evaluation, and composition
with switch, while, continue and indexed for posts. Four separate failure paths
check negative/upper index errors and failing len/range operands: handwritten
and generated Go panic; C++ at O0/O2 traps. Ten negative-source cases and sixteen
invalid KIR cases enforce type, bounds, shape and C ABI restrictions. KIR
roundtrip and native zero-initialization checks are separate gates.

`TestArrayForeignDifferential` adds **16 boundary seeds + 64 seeded values
(seed 9905), across six paths = 480 inputs**, plus entry. A separately compiled
C++ library and independent Go oracle compare the result, final state, rolling
trace and call count. This checks element construction order, array-returning
call/index order, index-before-RHS stores, array/scalar argument order,
evaluated length operands and equality operand ordering. External declarations
are trusted test contracts, not kenbi-verified imports. The trace matrix uses
valid indices; it does not assert identical Go/C++ panic text or recovery.

Go arrays and C++ `std::array` provide value storage without new managed-owner
allocation or reference counting. The measurements below are workload safety
and semantic evidence, not array-allocation counts, copy-speed benchmarks,
stack-capacity proofs or WCET guarantees. Nested/non-scalar arrays, indexed
compound updates, general addressable write bases, named range indices,
array C ABI layouts and checked-Go-to-KIR arrays remain unconnected.

Verification: Go 1.23.5, GCC 11.4.0, Clang 14.0.0, Valgrind 3.18.1, Linux AMD64.

| Gate | Actual result |
| --- | --- |
| Full root regression, `go test -count=1 -timeout 30m ./...` | Pass, all five packages: compiler 616.703 s; ownership 38.941 s; KIR 106.606 s; reporting 30.060 s; launcher 0.005 s |
| Full direct-frontend integration module | Pass, 27.730 s; all eleven matrices: **31,275 inputs + eleven entries**, source rejection/relocation checks and eight failure paths |
| Array source matrix | Handwritten Go = generated Go = C++ O0/O2; Valgrind, ASan and UBSan pass; focused integration package 5.004 s including source rejection and four failure paths |
| Stateful array matrix | Handwritten Go = separately linked C++; GCC O0/O2, Clang O2, Valgrind, ASan and UBSan pass; package 4.470 s |
| Array source standalone LSan | Pass, package 1.228 s; positive control detected 32 leaked bytes with expected exit 23 |
| Stateful array standalone LSan | Pass, package 1.426 s; positive control detected 32 leaked bytes with expected exit 23 |
| `go vet ./...` | Pass |

Broad tests use `GO_TO_NIM_SKIP_LSAN=1`; their skips are not LSan passes. A
restricted stateful-array LSan attempt also skipped because ptrace blocked its
positive control. The two compatible non-PIE runs above provide the actual LSan
evidence. ASan uses `detect_leaks=0`; standalone LSan and Valgrind independently
check leaks. Previous workloads are covered by the root regression, but the
new compatible LSan runs certify only these two array workloads.

Artifacts (before native test-driver code is appended):

| Workload | KIR SHA-256 | C++ SHA-256 |
| --- | --- | --- |
| Source arrays | `afa7e571df95b75b26821bac7bf603ddd82e831806844e2a9a0c7748d5252fc0` | `94d803f43a3db7d564728f99bb8a07d7e1223b977f9d00b85d81f690933f9585` |
| Stateful arrays | `bdf0d8d366299e1d475e5a500534ba6b2e04a3f440912007c7629b2a7966b7e3` | `03592ee706c4e374af2dc84d3eb090d2d6eaa92679d9789b29e74c9d761d04b3` |

The fixed version-1 catalog now records Go **2 complete + 16 partial + 26 pending
/ 44** (4.5% complete; 40.9% including partial), and C++ **2 + 19 + 27 / 48**
(4.2%; 43.8%). Only arrays moved from pending to partial; neither denominator
nor complete count changed. Legacy Go-to-Nim remains 29/87 supported and 67/87
including partial. These are planned-capability counts, not percentages of all
Go/C++ syntax or arbitrary programs.

Focused reproduction from the repository root:

```sh
GO_TO_NIM_SKIP_LSAN=1 go test -count=1 -v ./kir -run '^TestArray'
GO_TO_NIM_SKIP_LSAN=1 go run -buildvcs=false ./tools/kinmokusei-bridge \
  -frontend-root <path-to-frontend> -test -run 'Array'
go test -count=1 -v ./kir -run '^TestArrayForeignDifferential$/LSan'
go run -buildvcs=false ./tools/kinmokusei-bridge \
  -frontend-root <path-to-frontend> -test -run '^TestSourceBridgeArrayDifferential$/LSan'
```

### K3i scalar switch, integer range and feature-file separation

Date: 2026-09-09. This batch connects two source constructs rather than running
a full regression after each small case. Scalar value switch is represented
in KIR and emitted to native Go switch / staged C++ native-switch dispatch.
Fixed-width integer range is normalized by the direct checked adapter to scoped
KIR while, with a once-evaluated bound and independent iteration counter.

Implemented switch cases include eight integer widths, bool, runtime/multiple
case values, arbitrary default position, fallthrough, case-local bindings,
all-returning switches and nearest break/continue targets through nested loops.
Integer range includes all eight widths, const/mutable/blank/unused bindings,
negative/zero bounds, bound and binding reassignment, continue/break/return,
nesting, maximal uint8/int8 exhaustion and early break from a maximal uint64
bound. No fixture-specific iteration cap, heap dispatch object or runtime
ownership tracker is emitted.

The independent source oracles use native Go switch and integer range, not the
KIR normalizations. Each source matrix uses **27 boundary values + 64 seeded
values, across 20 paths = 1,820 inputs**, plus an entry probe. Seeds are 9811
and 9812. Thirteen switch and ten range negative-source cases preserve scope,
type, jump-placement and unsupported-shape boundaries. Fifteen invalid KIR
switch shapes fail validation/encoding/both emitters; separate checks reject
owners hidden in case bodies or expressions and check memory-policy traversal.

The separately linked C++ foreign-switch matrix uses **16 boundary seeds + 64
seeded values (9904), across six paths = 480 inputs**, plus entry. Its handwritten
Go oracle checks result, final state, rolling trace and call count. This checks
single subject evaluation, ordered first-match case testing, default/fallthrough
behavior, break/continue targeting, effects in empty/default-only switches, and
call-graph effect discovery inside case bodies. It does not certify imported
C++ contracts: declarations remain explicitly trusted, not kenbi-verified.

Type/non-scalar switches, ownership-bearing switch joins, collection/channel/
iterator ranges, captures, labeled jumps, named/generic/machine-width bounds and
the checked-Go source connection remain pending. The two catalog families moved
from pending to partial. Fixed goals/denominators remain unchanged:
Go **2 complete + 15 partial + 27 pending / 44** (4.5% complete; 38.6% including partial), C++
**2 + 18 + 28 / 48** (4.2%; 41.7%). Legacy Go-to-Nim remains 29/87 supported,
67/87 including partial. Input counts are not syntax-completeness percentages.

Verification on Go 1.23.5, GCC 11.4.0, Clang 14.0.0 and Valgrind 3.18.1,
Linux AMD64:

| Gate | Actual result |
| --- | --- |
| Full root regression: `go test -count=1 -timeout 30m ./...` | Pass for all five packages; compiler 467.497 s, ownership 28.656 s, KIR 67.234 s, reporting 22.475 s, bridge launcher 0.003 s |
| Full direct-frontend integration module | Pass, 26.417 s; all ten source matrices: **29,273 inputs + ten entries**, negative tests, four call-failure paths and relocation checks |
| New source switch/range native gates | Handwritten Go = KIR Go = C++ `-O0`/`-O2`; Valgrind, ASan and UBSan pass |
| New foreign-switch native gates | Handwritten Go = separately linked C++; GCC `-O0`/`-O2`, Clang `-O2`, Valgrind, ASan and UBSan pass; focused package 3.443 s |
| Foreign-switch standalone LSan | Pass, package 1.167 s; 32-byte deliberate leak detected by positive control, exit 23 |
| Source switch/range standalone LSan | Both pass, package 2.157 s; each positive control detected 32 leaked bytes, exit 23 |
| `go vet ./...` | Pass |

The broad runs explicitly separate standalone LSan with `GO_TO_NIM_SKIP_LSAN=1`;
those subtest skips are not counted as LSan passes. The compatible targeted runs
above certify only the three new LSan workloads, not every old suite. ASan has
leak detection disabled and is not substituted for LSan. Existing scalar KIR/C++
digests remain unchanged across the refactor.

The frontend monolithic adapter was separated into types, expressions, constants,
contexts, statements and assignment files, with dedicated switch/range lowering.
KIR validation is separated into module, statements, expressions, scalar types
and ownership flow. C++ module/signatures, statements, expressions, switch and
scalar runtime helpers have separate files. Native integration harnesses are
separate from feature tests. See `implementation-layout.md` for responsibilities.
These are internal organization changes, not new language-coverage credit.

Focused reproduction of the new batch:

```sh
go test -count=1 -v ./kir -run 'TestSwitch'
go run -buildvcs=false ./tools/kinmokusei-bridge \
  -frontend-root <path-to-frontend> -test \
  -run 'TestSourceBridge(Switch|Range)Differential|TestBridge(Switch|Range)Boundaries'
```

Artifact identity (SHA-256):

| Artifact | SHA-256 |
| --- | --- |
| Switch source | `9f8883ca3be4888e043c901b9e86409c0955cc4725f711a5558356ccb5c5f13b` |
| Independent switch Go oracle | `4657e5f56bac3ded2d08f933ec65455d497ba5c81e28a373a33989682fc5992a` |
| Switch serialized KIR | `d1040e93b11c3a06602f1ad32dd608fb322b164b69f3fcda555e19ecaf86e08a` |
| Switch generated C++ | `237080226cbbc86c565e4d0e0da06b203dfc27e694316cd9b2ce21e86a410387` |
| Range source | `c7de305d354cf99f2573b382c0030e641fc98d64ef839406e000aae3daa83bd1` |
| Independent range Go oracle | `48653800af93a44d366b7a63013434b40d2ceab26a47ab04f052775b672cb474` |
| Range serialized KIR | `4a50714ab7e9ea08c5622f29cd2938c39f813adb71f47763e4f4d7853ee3484b` |
| Range generated C++ | `fde63f9a610f67942861594f8c70375955966d5e8a973c36aba1bc2969729c85` |
| Independent foreign-switch Go oracle | `efae1ad6c1d8fc75b70dc237f405b503c371fd06f5bb43a34f2b3bb84da43c25` |
| Foreign-switch serialized KIR | `e501a04b4d81316e0283fa169e5bfead4521c0c8e9181b4ea9d670220724892b` |
| Foreign-switch generated C++ | `62f02739e1cb7c55f96cf5d564c5492683f9e2665b6ad15cd599f8cd1d86b1aa` |
| Switch validator | `48f9e91c8c6a8cd52619efeb10622f7f6b3060202b71ad7d17b51e1f7eebd4f1` |
| Shared exit analysis | `94db177dbc165169202b4c1c07d2cd64d2c90ea149fdace578b7b67eb4513f92` |
| C++ switch lowering | `84e65367e73e5af7f09f3f695efe61c7bd72739e3c4e5809f048cb67ceca4b52` |
| Range source lowering | `a77e950754dce6711e15d89eb7c17a972bfc1d5dda405fbc386c5a203e1960ee` |
| Switch source lowering | `41f45c75263361d39bc6c720fc7b8f7aef9f1e01e020373fb46d72f888ca91d2` |

### K3h void functions and call statements batch

Date: 2026-09-09. KIR now represents result absence as `void`, with empty
functions, bare return, fallthrough and direct-call discard. The direct checked
Kinmokusei adapter connects explicitly annotated void functions and call
statements, including scalar-result/void calls in for initializers and posts.
The entry still requires a scalar result. Void is not an ordinary value type.
Constructed hosted KIR also supports trusted void foreign-C++ signatures and
automatic scalar-owner cleanup through void callees. Source ownership,
`import cpp`, kenbi contracts and Go-side foreign C ABI linkage are not added.
This is shared type/control-flow lowering, not fixture-name or input matching.

Independent handwritten Go oracles cover three distinct workloads:

- Direct source: **91 values × 16 paths = 1,456 inputs**, plus entry. Tests
  cover recursion, bare returns, empty/fallthrough bodies, nine scalar-result
  discards and call-only for clauses. Four additional failure paths check
  division by zero through body, initializer, continue-post and transitive
  void calls: handwritten/generated Go must report the expected panic and
  generated C++ at `-O0`/`-O2` must raise SIGILL or SIGTRAP, not any arbitrary
  process failure. Thirteen negative source cases and checked-identity tests
  retain invalid-value, unsupported-expression and unreachable-code boundaries.
- Constructed owned KIR: **788 inputs**, nine payload types and both return
  branches. Borrow and consume inference remains active despite result absence.
  Plain C++ requires three allocations per case, at most one live at a time,
  and zero afterward. Separate instrumented executables use the default
  allocator. Use-after-consume, borrowed consumption and hidden loop-owner
  backedges are rejected. Go comparison concerns values, not GC timing.
- Constructed foreign KIR: **80 seeds × 8 paths = 640 inputs**, plus entry.
  A separately compiled native library has void/scalar overloads and stateful
  operations. Result, external state, rolling trace and call count must match
  handwritten Go. Nested stateful argument evaluation, local void helpers,
  recursion, early returns, loop continue and discarded scalar calls are covered.

Executed targeted verification (Go 1.23.5, GCC 11.4.0, Clang 14.0.0,
Valgrind 3.18.1; Linux AMD64):

| Gate | Result |
| --- | --- |
| KIR void batch and portable-template regression (`TestVoid\|TestPortableTemplate`) | Pass, 11.036 s; native Go/C++ roundtrip, 16 invalid KIR contexts, ownership checks and new differential matrices |
| Direct call bridge, failure paths and call-fixture relocation | Pass, 3.305 s; includes the 1,456-input matrix and four failure paths |
| Existing KIR header/type/return/block/loop/ownership/effect/generic boundaries | Pass, 29.446 s; targeted selection, not the complete KIR package |
| Existing direct-source scalar/for matrices, source rejection and eight-fixture relocation | Pass, 6.481 s; 584 + 2,457 runtime inputs plus their entries; prior scalar/for artifact digests unchanged |
| New matrices: Valgrind, ASan, UBSan | All pass; ASan leak detection disabled because standalone LSan is separate |
| Foreign native compiler matrix | GCC `-O0`/`-O2` and Clang `-O2` pass against handwritten Go |
| New owned and foreign LSan subtests, compatible targeted run | Pass, package 2.482 s; each positive control detected 32 leaked bytes with exit 23 |
| Direct call LSan subtest, compatible targeted run | Pass, package 0.962 s; positive control detected 32 leaked bytes with exit 23 |
| Versioned progress catalog and generated-report consistency | Pass, 0.293 s; no denominator or status promotion |
| `go vet ./kir ./tools/coverage-report` | Pass |

Initial restricted LSan controls skipped under ptrace; those skips are not pass
evidence. The compatible runs above supply the pass evidence for these three
new workloads only, not retroactive certification of other owned suites.
The same-name function/local test follows the frontend's checked call identity;
it does not substitute Go's source lookup rule.

No full regression or legacy Go-to-Nim/Nim matrix was run for this batch.
The source inventory is now eight fixtures with 25,633 inputs plus eight
entries; only the selected matrices above were executed here. The helper can
reuse an explicitly supplied disposable `GOCACHE` across the batch; it retains
a private temporary cache when none is supplied. Cache reuse is a test-build
optimization, not a generated-program speed claim. LSan helpers use the same
positive control and non-PIE instrumentation; production output is unchanged by
that harness choice. No comparative runtime or WCET benchmark is asserted.

Reproduce the new batch from the project root, with a compatible LSan runtime:

```sh
go test -count=1 -v ./kir -run 'TestVoid'
go run -buildvcs=false ./tools/kinmokusei-bridge \
  -frontend-root <path-to-frontend> -test \
  -run 'TestBridgeCall|TestSourceBridgeCall|TestBridgeIdentityStableUnderOffsetsAndRelocation/calls'
```

Artifact identity (SHA-256):

| Artifact | SHA-256 |
| --- | --- |
| Call source | `b3426d0bc434aab35d9b55ff9c2e187f51c1a6a68341d6ba3702dffd1b180df2` |
| Independent call Go oracle | `f0decc6e7a34c93e6914d7b652a26b6bdc2f54ae70b1434bcd8744b727f8d0c6` |
| Call serialized KIR | `3bcd27eea8ae9bff912f6aa00301f0a47bbb4df219d5d5bad900c9ac6ea6f1d8` |
| Call generated C++ | `0dede8f509be170bc892246499d5373572ee5e1d8cce9930cdea94d064ea76d6` |
| Independent void-owner Go oracle | `a78a8ed6a6031ae3c489cc50918a88478fc4129ced7168be41e97177f0899a0a` |
| Foreign header | `bc85a16319a84e2475a9a75d5e4ba888be977adc4dfbe0556ae8a73ca37d8785` |
| Foreign C++ library | `0f98e4208a040b9d3d58a8c5dd80995be0b4faedb9690623664da7430d64485c` |
| Independent foreign Go oracle | `9bea8b20b4bfbb65a4ea17202c4685a4f85329043b4d182f693c17bc98fe1703` |
| Foreign serialized KIR | `3d0bb0323c4b1b54e02e17b1e87f214824d9174f8f6665f36b0c6086a2de3d65` |
| Foreign generated C++ | `f51412e926466e6ed2fe4e78bacc442e530a3bc1e68b619b655b478651c308cf` |
| KIR validator | `6434c8d14890cf2c0ec623ff460e256bf129c6d37ca9da852e1ee80130accc35` |
| Go emitter | `87a1a0388fdd49ae015088a43afb58bf484022b998c1f587a6fef028c685326a` |
| C++ emitter | `1f50bfa66f81e11ff2bc971c21f1bac2143b7530ecb4b81719e0d82cb380d5c1` |
| Direct checked adapter | `6d5915bda0229c3f5b1a3a01610f31bdd1f8d0f518e69053b9817cf2922c4e0e` |
| For normalizer | `10c66c95ab419ed16d705b78f39b23c08d7fe735eedc0d74a7a06ba5413dff36` |

### K3g scalar three-clause for through the direct frontend

Date: 2026-09-09. Checked Kinmokusei `for` now lowers into existing KIR
`block`/`while`, then either Go or C++20. Initializer declarations/identifier
updates, boolean conditions, identifier assignment/update posts and omitted
clauses are accepted. RHS calls are retained. Continue edges belonging to the
current loop execute the post once; nested-loop continues, break and return
do not execute its post. Normal fallthrough gets a trailing post, but a body
whose paths all stop does not gain unreachable generated statements. Checked
declaration identity and lexical blocks preserve initializer/body shadowing.
No test-specific loop bound or first-iteration flag is emitted.

The independently handwritten `for_oracle.go` uses native Go for loops, not
the bridge normalization. **27 boundary seeds + 64 seeded values (9809), across
27 paths = 2,457 inputs plus an entry probe** match generated Go and C++.
The paths cover all eight fixed-width integer payload types, zero iterations,
omitted clauses, nested for/while combinations, continue in nested blocks,
all-jump branch endings, early returns, assignment/call/shift/decrement posts,
loop-scoped constants and a boolean post. Three final paths ensure a division-
by-zero post is not executed after break/return or when the loop is empty.
Eleven structural cases plus an absent-post check verify continuation edges,
nested-loop boundaries and non-mutation of input statement trees. Thirteen
source boundary rejections retain scope/type/const/unreachable-code checks.

Go **1.23.5**, GCC **11.4.0**, Clang **14.0.0**, Valgrind **3.18.1**, Linux
AMD64. Final verification:

- Direct bridge suite, with standalone LSan separated: **PASS, 21.484s**.
  All seven source matrices pass generated Go, GCC `-O0`/`-O2`, Valgrind,
  ASan and UBSan comparisons: **24,177 inputs plus seven entry probes**.
  K3g's test takes 2.13s in this run; these elapsed times are not benchmarks.
- Full root `kir` package regression, LSan separated: **PASS, 84.976s**.
- Compiler `TestKIR|TestSourceOutput` regression, LSan separated:
  **PASS, 69.388s**. This is not a full root `go test ./...` rerun.
- Full reporting package: **PASS, 8.178s**. Goal/ID fingerprints and fixed
  denominators remain unchanged; generated progress documentation matches.
- Root `go vet ./...`: **PASS**. The separate bridge suite also runs Go's
  normal test vet checks in its own module.
- Restricted standalone LSan control: **SKIP under ptrace**, not leak-free
  evidence (0.945s package time). The compatible targeted repeat **PASS,
  0.916s** (LSan subtest 0.60s): the control detects 32 leaked bytes with exit
  23, then the generated for workload exits successfully with matching output
  and no reported leak. Existing matrix LSan gates were not all rerun.

Native test flags retain warning-clean C++20, exceptions/RTTI disabled,
frame pointers and nonrecovering sanitizer failures. ASan uses leak detection
off and is not substituted for the standalone LSan gate; Linux LSan retains
non-PIE instrumentation and its positive control. Valgrind leak errors fail
the test. The first focused run's 2,184-input oracle matrix passed, but one
negative test expected the wrong diagnostic wording after return. Only that
assertion was corrected to the existing `return must be final` rejection;
no rejection was weakened. The final fixture adds the three guarded-post paths.

The existing scalar-loop ownership gate remains in force. Owner/aggregate
iteration values, captures, call-only initializer/post statements, labeled
jumps, checked-Go for lowering and guaranteed-return analysis remain pending.
Post code can be duplicated at scalar continue sites; correctness/sanitizer
results do not prove a code-size or speed bound. No new managed allocator or
manual-release requirement is introduced. No composed KIR -> Go -> Nim -> C
execution or frontend production CLI integration is claimed.

The version-1 planned `for-loops` goal moves from pending to partial on both
targets: Go **2 supported + 13 partial + 29 pending / 44**, **4.5% complete,
34.1% including partial**; C++ **2 + 16 + 30 / 48**, **4.2% complete, 37.5%
including partial**. The retained Go-to-Nim syntax catalog remains **29/87**
supported and **67/87** including partial. Neither workload count is used as
a syntax numerator.

Focused reproduction from the project root:

```sh
GO_TO_NIM_SKIP_LSAN=1 go run -buildvcs=false ./tools/kinmokusei-bridge \
  -frontend-root <path-to-frontend> -test \
  -run 'TestBridgeFor|TestSourceBridgeForDifferential'
go run -buildvcs=false ./tools/kinmokusei-bridge \
  -frontend-root <path-to-frontend> -test \
  -run '^TestSourceBridgeForDifferential$/LSan'
```

SHA-256 evidence (temporary binaries/caches are removed after verification):

- `integration/kinmokusei/for.go`: `46df9ef9ae2dada315e0637e3794c01ff023336a7a479baa5e8dd0fa2e4e0614`
- `integration/kinmokusei/testdata/for.km`: `e7c549baf03c6b89c3f94552d008577e403718a1a74c83b6eeade8d5baa6e9ad`
- Handwritten `integration/kinmokusei/testdata/for_oracle.go`: `dce27b61cc1ea53d45961e873319720a7c9cdf1811c47f81b44dc19ba50079c5`
- Encoded KIR: `66f5df21a65c3cf5d95dfc303885f688259d15437ee293d78024d8834276281f`
- Generated C++ before the test driver: `7ec0b0c17700b66b93f3774f149c774a79e77aed6dedd075c9d873aa387b2eb1`

### R1 versioned Go/C++ planned-capability reporting

Date: 2026-09-09. This reporting-only increment adds the version-1 checklist in
[backend-progress.md](backend-progress.md), with 40 shared semantic goals and
separate target extensions. Go: **2 supported + 12 partial + 30 pending / 44**
(**4.5% complete; 31.8% including partial**). C++: **2 supported + 15 partial +
31 pending / 48** (**4.2% complete; 35.4% including partial**). The denominators
include planned work; they are neither whole-language syntax percentages nor
time/effort estimates. This is the initial KIR checklist baseline, not a
decrease from the unrelated legacy Go-to-Nim **29/87** and **67/87** metrics.

Each row has a fixed goal/ID, current scope, remaining work, direct frontend
connection status and, for implemented scope, production-file and named-test
references. The catalog collector checks files and test declarations; it does
not execute the referenced native/differential tests or certify their results.
Version/goal fingerprints, exact totals, source/backend separation and generated
document consistency are regression-gated. Promotion still requires semantic
review and the applicable independent differential/native-safety gates.

Verification on Go **1.23.5**, Linux AMD64:

- `go test -count=1 ./tools/coverage-report`: **PASS, 6.278s** in the final run.
  This includes six new reporting tests, 22 invalid-record cases, two fixed
  target catalogs, Markdown/JSON/document checks and six CLI mode cases.
  The preceding reporting-suite run passed in 8.964s; the final run includes
  the explicit planned goto scope and blank-remaining-work rejection.
- Existing collection still passes its **39** handwritten-Go workload,
  **1,535/1,650** covered/total AST-statement, **86/86** accepted-feature,
  **29/38/20 out of 87** legacy syntax and **6/27/49 out of 82** upstream
  contract assertions. This does not rerun generated-Nim equality.
- `go vet ./...`: **PASS**.
- The built progress-only CLI works with no compiler/Go tools on its search
  path and leaves no report-owned temporary artifacts. JSON has no unmeasured
  fixture, coverage, registry-verification or test-run fields. Conflicting
  workload/registry options and unknown formats are rejected.

No compiler/KIR runtime or memory-management implementation changed. No new
generated Go/Nim/C++ semantic-equality or Valgrind/ASan/UBSan/LSan run is claimed;
their preceding increment records remain separate. Suite elapsed time is not
a generated-code performance benchmark. Temporary verification caches are
disposable, not retained evidence archives.

Version-1 goal-definition SHA-256 (ordered `ID<TAB>goal<LF>` records):

- Go: `6a7a7dc24d3bf03cfe176ca6587e5e75342c73b83dceea945301b2aef04b61c2`
- C++: `216432947a61e79113f45859ce4f492563902b00025aa513b94c339f38bd7199`

Artifact SHA-256:

- `tools/coverage-report/backend_progress.go`: `313dcc3fdd5884c2d86e1adc342929ce4261fdf6c076f78a9a6e3ad753502560`
- `docs/backend-progress.md`: `413eced220ba9b12563b1536a73c5545cd3b52efdd2d48b5db682a484e9bdd43`

### K5b ordered stateful foreign-C++ calls

Date: 2026-09-09. `effects: "stateful"` now admits nonthrowing scalar foreign
functions that read or update external state. A compile-time call-graph fixed
point propagates their effects through local and recursive functions. Eager
multi-argument expressions with potentially stateful argument trees evaluate
scalar temporaries left-to-right, once each, before the final operation. Native
`&&`/`||` keep conditional RHS evaluation; loop conditions stay inside loops.
Pure-only output, including the K5a fixture's KIR/C++ digests, remains unchanged.
No kenbi verification, foreign owners or source import connection is implied.

`foreign_effects.cpp` is compiled separately against its header. The independent
handwritten `foreign_effects_oracle.go` supplies expected observations for
**80 seeds × 16 paths = 1,280 inputs plus an entry probe**. Sixteen explicit
seeds and 64 seeded pseudorandom values exercise nested calls, subtraction,
comparison, both short-circuit operators, transitive helpers, bounded recursive
calls, loop-condition effects/continue, assignment, discard, narrowing, unary
negation and shifts. Every record compares the return value, final 32-bit
external state, a rolling 32-bit tag trace and exact call count. The trace is
a checksum, not a complete event log or a proof against all possible reorderings.
Fixture loop/recursion bounds are not hard-coded into production emission.

Final focused K5b non-LSan tests passed (**9.334s** package time). GCC `-O0`/
`-O2`, Clang `-O2`, Valgrind, ASan and UBSan agree with the Go oracle. The shared
foreign-library harness now also runs Clang `-O2` for K5a. The earlier combined
focused run passed (**57.947s**) before the additional generic/owner boundary
controls; it is not substituted for the final regression below.

Initial standalone LSan skipped both foreign-library workloads at the positive
control under ptrace. The compatible non-PIE rerun passed both in **8.941s**
package time (K5b LSan subtest **3.69s**). Each first detected 32 deliberately
leaked bytes with expected exit 23; each generated workload then exited zero
without leak findings. ASan disables leak detection, UBSan is nonrecovering and
Valgrind treats leak errors as failures. Existing one-minute execution/build
timeouts remain test containment, not production WCET evidence.

Structural tests verify a mutually recursive effect group in both declaration
orders. Four rejected expression shapes cover direct/hidden owner values and
direct/hidden generic types through Validate, Encode and C++ emission. Two
positive controls retain owner operations when the sibling is pure; unrelated
stateful declarations do not ban ordinary ownership. These checks preserve the
temporary restriction against sequencing ownership-bearing argument trees.
The pre-existing malformed foreign-effect test now rejects an unknown effect
name instead of the newly supported `stateful` contract.

Final regression with standalone LSan separated:

- Full `go test -count=1 ./kir`: pass, **326.905s**.
- `go test -count=1 ./internal/compiler -run 'TestKIR|TestSourceOutput'`: pass,
  **271.897s**; root `go vet ./...`: pass.
- Full non-LSan Kinmokusei bridge suite: pass, **62.575s** package time. Its six
  preceding KIR/C++ fixture digests remain unchanged.

The full root `go test ./...` was not rerun in K5b. Suite elapsed times are not
runtime benchmarks or comparable speedup/slowdown evidence; no implementation
coverage or performance percentage was collected. Reproduction:

```sh
GO_TO_NIM_SKIP_LSAN=1 go test -count=1 -v ./kir -run '^TestForeign(CPP|Effects)'
go test -count=1 -v ./kir -run '^TestForeign(CPP|Effects)Differential$/LSan'
```

Use a compatible environment for LSan; skipped controls are not passes. The
toolchain is Go 1.23.5, GCC 11.4.0, Clang 14.0.0 and Valgrind 3.18.1 on Linux
AMD64. SHA-256 fingerprints:

| Artifact | SHA-256 |
| --- | --- |
| `foreign_effects.hpp` | `f79ac4df5282128716280768fb6c78afd678d0b5f6977c672271593f5766990c` |
| `foreign_effects.cpp` | `d4e853e28ad44e3e6f927d4b296e59d63a0a0b1e6559a64318d89c126f2e9459` |
| `foreign_effects_oracle.go` | `1cac9f9ad7a67b5bd9c27a3cb939768f2dd2ffc2aa9ae271d5df7e5325e6d796` |
| Serialized KIR | `4d347f3f1dbe60a0b4931dbb8560d5ea52a47411ad282a0ff7d463745ae47b0b` |
| Generated C++ before test driver | `c9200f1ec61415cdf002543191bb8aa0779d53739055e8f15ddbb720a1fed9f0` |

Two constructed-KIR foreign workloads now total **2,000 inputs plus two probes**,
separate from the source bridge's 21,720 inputs plus six probes. Go C ABI
lowering, `import cpp`, kenbi evidence, foreign owners and general ownership/
generic sequencing remain pending. Legacy Go-to-Nim syntax remains **29/87
complete (33.3%)**, **67/87 including partial support (77.0%)**.

### K5a trusted scalar foreign-C++ calls

Date: 2026-09-09. KIR `Function.foreignCPP` connects body-less scalar foreign
declarations to native C++ wrappers. Declarations identify a relative header,
qualified symbol, pure/nothrow effects and an explicit trusted reason. The
generated function-pointer type checks exact parameter/result types and
`noexcept` against the actual header and selects matching overloads. It does
not prove the external implementation safe or pure. Ten trusted declarations
are visible in the KIR summary; no kenbi-verified count is claimed. Scalar
signatures do not imply freestanding safety, so hosted metadata is required.

The new independent fixture consists of `foreign_cpp.hpp`, separately compiled
`foreign_cpp.cpp`, and handwritten `foreign_cpp_oracle.go`. **80 input pairs ×
nine scalar types = 720 inputs**, plus one entry probe using a nullary external
call nested in another call. Sixteen explicit values and 64 seeded values cover
bool and signed/unsigned 8/16/32/64-bit overloads. Inputs are passed at runtime,
not embedded in production emission. Header and object linkage are real; the
test does not replace the external function with an emitted KIR body.

Focused non-LSan tests: **pass, 12.295s**. Handwritten Go and linked generated
C++ agree at `-O0` and `-O2`; Valgrind, ASan and UBSan pass. The initial test
harness incorrectly used the integer-conversion helper to decode a boolean
input and failed native compilation. Only harness input decoding was corrected
to `value != 0`; production conversion rules were not expanded or weakened.
The failed attempt is not native-safety evidence.

Standalone LSan initially skipped at its positive control under ptrace. A
separate compatible non-PIE rerun passed (**3.607s** package time, **2.96s** LSan
subtest). It first detected 32 deliberately leaked bytes with expected exit 23;
the library workload then exited zero without leak findings. ASan has leak
detection disabled; UBSan is nonrecovering; Valgrind treats reported leak errors
as failures. Executable and compilation checks have one-minute timeouts. Tool
versions: Go 1.23.5, GCC 11.4.0, Clang 14.0.0, Valgrind 3.18.1, Linux AMD64.

`TestForeignCPPValidation` rejects **25** malformed declarations/calls through
Validate, Encode and both emitters. Cases cover owners, borrows, generics,
freestanding use, bodies/exports/entry misuse, stateful/throwing contracts,
missing trust reasons, false `verified` claims, path/source injection and call
signature mismatches. Valid foreign KIR is also explicitly rejected by Go
emission until a C ABI lowering exists. Roundtrip tests check trusted counts,
digest changes when contracts change, include deduplication and escaping of
audit text. Existing body-less nonforeign functions remain invalid.

`TestForeignCPPHeaderContract` exercises **nine declarations on each of GCC and
Clang**: two accepted controls (exact and overloaded signatures), seven rejected
cases (wrong return width, throwing, wrong arity, reference result, variadic,
nonfunction symbol and parse failure). Rejecting everything cannot pass this
gate. The compiler checks are not a general C++ parser or kenbi substitute.

Regression: full `go test -count=1 ./kir` passed (**123.484s**), focused
`go test -count=1 ./internal/compiler -run 'TestKIR|TestSourceOutput'` passed
(**109.805s**), and root `go vet ./...` passed. The full non-LSan direct-source
bridge suite passed (**22.371s** test-package time); its six preceding fixture
KIR/C++ fingerprints remain unchanged. Standalone LSan was separated from these
regressions. The full root `go test ./...` was not rerun in this increment, and
no new implementation-coverage or performance percentage was collected.

Focused reproduction from the project root:

```sh
GO_TO_NIM_SKIP_LSAN=1 go test -count=1 -v ./kir -run '^TestForeignCPP'
go test -count=1 -v ./kir -run '^TestForeignCPPDifferential$/LSan'
```

The LSan command requires a compatible execution environment; skips are not
passes. Standard test temporary directories are cleaned automatically. SHA-256
fingerprints identify this fixture/output, not all external library dependencies:

| Artifact | SHA-256 |
| --- | --- |
| `foreign_cpp.hpp` | `0ac750df5833b98fbd1a2521f8b57dd933937aa471724c29b1a0aa6c5c64cc8e` |
| `foreign_cpp.cpp` | `653a6668d93319a1b226d2da877afa61fbfb419939e8c112d8f7f7dc9d284c8a` |
| `foreign_cpp_oracle.go` | `ec1e5ae0e39897db319938c784924f1120c1269fe6d3d535533f612a1c52dc55` |
| Serialized KIR | `ee255f163c39d8f79e8bfdb823987331bb062103fe5067f8619d536cc45acb84` |
| Generated C++ before test driver | `12f0abf128ad147ff819fc529d53ef99de98fad5fd845360deb05d53c7b2a1f0` |

This is a backend integration slice, **not `import cpp` source support**. Go
foreign-call emission, external owners/classes/methods, automatic annotations,
dependency-bound kenbi evidence and foreign effect sequencing remain pending.
The 720 cases are separate from the 21,720 direct-source bridge cases. Legacy
Go-to-Nim syntax remains **29/87 complete (33.3%)** and **67/87 including partial
support (77.0%)**; neither metric is C++ interoperability completeness.

### K3f unlabeled loop jumps from actual source

Date: 2026-09-08.

Kinmokusei `break` and `continue` now lower directly from checked branch AST
nodes to validated KIR operations and native Go/C++ loop jumps. They target the
nearest enclosing loop, including through lexical blocks and conditional
branches. Validation distinguishes a block that cannot fall through from a
function return: all nine pairs of return/break/continue branch endings are
checked, and a loop absorbs body termination rather than terminating its
continuation. Statements following an unconditional return or loop jump are
rejected. Loops still require a returning continuation under conservative
zero-iteration analysis. Labeled jumps and the older checked-Go `for` adapter
are not connected by this increment.

The scalar-only loop restriction is unchanged. Tests ensure both untouched and
already-moved outer owners retain their state after loops containing jumps.
There is no new runtime ownership analysis, manual cleanup requirement or
claim that ownership-bearing loop exits are implemented.

`jumps.km` is compared with independently handwritten `jumps_oracle.go`:
**91 values × 16 paths = 1,456 inputs**, plus an entry probe. The matrix uses
27 explicit values and 64 seeded values, exercising eight integer widths,
nearest-loop targeting, nested blocks, mixed return/jump branches, condition
functions and per-iteration const snapshots. Loop bounds belong to the fixture,
not production lowering. Root KIR tests add two roundtrip/native-execution
cases, nine branch-ending pairs, fourteen invalid-jump cases checked through
validation/encoding/both emitters, and the outer-owner state checks.

Full non-LSan bridge integration: **pass, 9.657s** test-package time, excluding
launcher compilation. The six fixtures total **21,720 inputs plus six entry
probes**. Handwritten Go, generated Go and C++ `-O0`/`-O2` agree; Valgrind, ASan
and UBSan pass for all six. The bridge also passes 29 boundary rejections,
sixteen Go/bridge overflow pairs and all six relocation/roundtrip checks.
All five preceding fixture KIR/C++ fingerprints remain unchanged.

The initial standalone-LSan run skipped all six workloads because the positive
control was blocked by ptrace; this is not pass evidence. A separate compatible
non-PIE run passed all six workloads in **5.362s** package time (jump LSan
subtest **0.58s**). Each first detected the deliberate 32-byte leak with expected
exit status 23; generated workloads then exited zero without leak reports.
ASan remains separate with leak detection disabled. Native toolchain baseline:
GCC 11.4, Clang 14 and Valgrind 3.18 on Linux AMD64. These scalar workloads do
not independently certify the owned-storage workloads or establish performance.

Root regression with standalone LSan separated: `go test -count=1 ./kir`
passed (**62.352s**), and `go test -count=1 ./internal/compiler -run
'TestKIR|TestSourceOutput'` passed (**64.928s**). Root `go vet ./...` and launcher
tests passed (launcher **0.006s**). The full root `go test ./...` was not rerun
in K3f; K3e's full-root evidence below remains historical. No new implementation
coverage percentage was collected.

Reproduction uses the bridge commands in
[kinmokusei-frontend-bridge.md](kinmokusei-frontend-bridge.md), including the
separate six-fixture LSan selection. SHA-256 fingerprints:

| Artifact | SHA-256 |
| --- | --- |
| `jumps.km` | `f8161df370e9b98498e731e76b9c19f737bc98b18ce0b97b06d6a7a3f8dea8e3` |
| `jumps_oracle.go` | `a50c013581444fcdf2ec7905c6296c065c6519641fe804ac7a82855a52dea8cf` |
| Serialized KIR | `bde134e6fd22dedc645f71f4e543f3868f31ef25a6ea622d74354470dfc7dd34` |
| Generated C++ before test driver | `c57858484602e25ac38c8db8ec67bcf8fd70f7401bfb6daffa9fe6d77057c66a` |

The inspected frontend AST/checker file hashes remain those recorded in K3e;
they identify the inspected APIs, not a locked full-frontend revision.
`for`/range, labeled jumps, ownership-bearing loop values, iteration/WCET
guarantees, normal frontend CLI integration and the composed Nim/C route remain
pending. Legacy Go-to-Nim syntax counts are unchanged: **29/87 fully supported
(33.3%)**, **67/87 including partial support (77.0%)**. These are not a KIR or
Kinmokusei language-completeness percentage.

### K3e scalar while loops from actual source

Kinmokusei `while` now lowers to a validated KIR `while` with boolean condition
and lexical body. Go emits a native conditional `for`; C++ emits a native
`while`. Conditions are re-evaluated each iteration, locals are initialized per
iteration, nested loops and body-local returns are connected. Return analysis
conservatively permits zero iterations and requires a returning continuation.
`break`/`continue`, `for`/range, ownership-bearing loop values and iteration/WCET
proofs remain pending. The older checked-Go adapter's `for` AST is unchanged.
This is an additive version-1 operation; old consumers must reject an unknown op.

The scalar-only restriction recursively checks types in statements, conditions,
arguments and type arguments. It cannot be bypassed by passing an owner to a
scalar-returning call. Existing outer move state survives a loop; a body return
does not skip checks on the zero-iteration continuation. Independent resources
internal to scalar callees remain under their function-level policy. No source
owner connection or general ownership backedge invariant is claimed.

`while.km` is compared with independently handwritten `while_oracle.go`:
**91 values × 16 paths = 1,456 inputs**, plus an entry probe. The 27 explicit
boundary/control values and 64 seeded values exercise eight integer widths,
per-iteration runtime const snapshots, zero iterations, a condition function,
early return, nesting, shadowing, a boolean loop flag, an empty body,
all-returning branches and short-circuited division. Bounds are in the fixture,
not hard-coded into the translator. Each Go/native execution has a one-minute
test timeout. Go is built first and the executable is run directly, so timeout
cancellation does not target only a `go run` parent. This is not a WCET policy.

The first native attempt failed during compilation: direct `x < x` emission
triggered `-Werror=tautological-compare`. The fixture and warning gate were kept.
C++ generation now normalizes comparisons of the same fixed-width scalar
variable to the known boolean result, preserving a syntactic read so local
variables used only by the comparison remain warning-clean. Calls and generic/
ownership-bearing comparisons are not folded. Tests cover 50 scalar comparison
forms (six operators for eight integer types, two boolean equalities), retained
calls, and native compilation of a local used only by a comparison. Earlier
failed compilations are not native-safety passes.

Final full non-LSan bridge integration: **pass, 11.631s** test-package time,
excluding launcher compilation. Handwritten Go, KIR Go and C++ `-O0`/`-O2` agree;
Valgrind, ASan and UBSan pass for all five fixtures. Combined direct-source
execution is **20,264 inputs plus five entry probes**. Existing four fixture KIR
and C++ fingerprints remain unchanged. Roundtrip/relocation checks pass for all
five. The bridge has 26 boundary rejections and sixteen Go/bridge overflow pairs;
root tests additionally check malformed loop fields/conditions, scope escape,
missing continuation returns, pending break/continue, hidden owner uses and
ownership state before/after a loop.

Restricted standalone LSan skipped all five positive controls under ptrace.
The compatible run then detected each intentional 32-byte leak (expected exit
23), and all five real workloads exited zero with no reported leaks. Package
time: **4.980s**; the while LSan subtest took **0.59s**. Linux non-PIE leak
instrumentation, separate ASan/UBSan/LSan gates and honest skip reporting remain
unchanged. This is evidence for executed scalar workloads, not for arbitrary
programs, ownership-carrying loops or strict embedded execution.

Root `GO_TO_NIM_SKIP_LSAN=1 go test -count=1 ./...` passed with the initial loop
implementation: compiler **520.044s**, ownership **32.170s**, KIR **63.809s**,
coverage-report **24.195s**, launcher **0.004s**. That run started before the
self-comparison fix. After the production fix, focused compiler KIR regressions
and KIR loop/owned/scope/discard tests passed: compiler **90.101s**, KIR **48.551s**.
The final loop/self-comparison unit rerun, including added outer-ownership checks,
passed in **10.160s**. Root `go vet ./...` passed after the production changes.
The full/focused runs overlap other validation work, so these timings are not
compiler or runtime benchmarks. Standalone LSan was separated, not counted as
passing in those skip-configured root runs.

Reproducibility fingerprints:

- Kinmokusei fixture: `sha256:e92c6eabba670743456fea3ce2db633c56d7b24692071ac7eb0a60be363c37c5`
- Handwritten Go oracle: `sha256:3d649e78e633b472b22e73174d7e3fd50ddddfb32b967b5f245ecb1c8e1fd4ca`
- KIR: `sha256:b3decbf2e4e005d797aabf709026e3432b261f5da570f14203fe8192d6b06b5f`
- C++ before driver: `sha256:a13c40258b40526882c91298c73b36e26656cb13ad92a77986f59b5d72fbfe0b`

Inspected frontend AST/compiler API hashes remain those in K3d; no frontend files
were edited. The earlier K2h **88.3%** implementation coverage is now historical,
not a fresh measurement of the modified KIR tree. Legacy Go-to-Nim syntax remains
**29/87 = 33.3% complete**, **67/87 = 77.0% supported-or-partial reach**. The
retained Nim path is regression-tested, but composed frontend -> KIR -> Go -> Nim
-> C integration, frontend CLI delivery and broader loop forms remain pending.
Task-owned temporary outputs and caches are removed after recording results.

### K3d contextual nonconstant shifts

The direct checked-frontend bridge now resolves the width of nonconstant
untyped shifts such as `1 << n` from a declaration, assignment, return type,
conversion, function parameter or typed binary peer. Context propagates through
unary and nested binary expressions. Pure constant subexpressions are folded
first, so they are not narrowed prematurely. Explicit operand types are retained;
the independent type of a shift count never inherits the shifted value's width.
This is compile-time normalization using the existing scalar KIR model, not a
new runtime type check or managed representation.

The `context.km` fixture and independently handwritten `context_oracle.go` test
**83 values × eight widths × 11 contexts = 7,304 inputs**, plus an entry probe.
The values contain 19 explicit counts/boundaries and 64 seeded values. The oracle
uses concrete native Go generic instantiations, not frontend-generated output or
an interpreter for KIR. Contexts are local initialization, assignment, compound
assignment, conversion, function argument, typed peer on the left/right, unary
complement, comparison, independent uint64 shift counts and nested return shifts.
Counts include exact-width/oversized values; uint64 counts above 255 ensure that
narrow targets cannot accidentally truncate the count. This is targeted shift
evidence, not exhaustive arithmetic or negative-count trap coverage.

Final full non-LSan integration run: **pass, 6.770s** test-package time, excluding
launcher compilation. Generated Go and C++ `-O0`/`-O2` match the handwritten oracle;
Valgrind, ASan and UBSan pass on all four fixtures. Combined execution is
**18,808 input comparisons plus four entry probes**. KIR/C++ fingerprints for the
three preceding fixtures remain byte-for-byte unchanged. Serialization roundtrip
and relocation/whitespace checks also pass for all four fixtures.

There are now 23 boundary rejections, including unresolved machine-width contexts
such as `(1 << n) == 0` and the inner count expression in `1 << (1 << n)`. The
adapter does not substitute the boolean result type or outer value type for a
missing machine-width context. Eight new negative pairs verify against Go's
type checker that a too-large constant operand is rejected *before* a runtime
right shift, even when the eventual mathematical result could fit. Alongside the
preceding eight intermediate-constant overflow pairs, all sixteen overflow pairs
pass, with no partial KIR emitted. Structural checks ensure no untyped runtime
expression reaches the final module and all eight wide-count probes retain
uint64 counts. Existing constant-storage checks remain passing.

Restricted standalone LSan skipped at all four positive controls under ptrace;
that run supplies no leak-free evidence. A compatible run passed all deliberate
32-byte leak controls (expected exit 23), then all four actual workloads with
exit zero and no reported leaks: **3.644s** package time, LSan subtests scalar
**0.59s**, updates **0.62s**, constants **0.69s**, context **0.65s**. Linux non-PIE
instrumentation remains test-only; ASan still does not stand in for standalone
LSan. These are executed scalar-workload results, not a claim about arbitrary
source programs, general ownership, strict embedded suitability or C++ speed parity.

Context fixture fingerprints:

- Kinmokusei fixture: `sha256:6aaba8c108e5313cd2280023fc00578d4ddc053b9c79f032bad8a4e11aa3a1de`
- Handwritten Go oracle: `sha256:d576fd166514267319a36f55c4a7cc6ad76c32190155f40c23d958d0a5008e83`
- KIR: `sha256:f45269a040f77191c7ff75784f71d3805367b47dd8be4d6ef832a51bcc23f864`
- C++ before driver: `sha256:ac654fd04a46d740663e0adc3064e5f54d9131ad38a2a45d4616833d6327726e`
- Inspected frontend `internal/ast/ast.go`: `sha256:09e5ca222619053501a5b12d1838a452aa3fa200582b3a5bb7fec109c32ad140`
- Inspected frontend `internal/compiler/compiler.go`: `sha256:4863aeb34952d1cf79f931ab848e738cb7d2a4c02d73e4f1f52d827c4f322485`

The AST API file has changed since K3c during independent frontend work. The last
two fingerprints describe inspected API files, not a locked full frontend revision.
This increment did not edit that checkout or bypass its checker. Root launcher
tests pass (`0.004s`), and root `go vet ./...` passes. Root compiler/KIR backend
production code and the retained Nim path are unchanged, so preceding root
full-suite/implementation-coverage evidence is not presented as a new full run.

Default machine-width values, multiple results, broader control/data shapes,
frontend CLI integration and the composed Nim/C route remain pending. Go-to-Nim
syntax stays **29/87 = 33.3% complete**, **67/87 = 77.0% supported-or-partial reach**.
This frontend connection increment does not alter that catalog. Task-owned
temporary artifacts and caches are removed after recording verification.

### K3c local constants and runtime read-only bindings

Kinmokusei `const` permits runtime initialization; it is not synonymous with a
Go compile-time constant. The direct adapter now connects local fixed-width
integer and boolean const bindings with two separate rules:

- Pure initializers become typed KIR constants, substituted by checked
  declaration identity. Constant aliases retain their type. Unsigned complement
  uses its operand width; constant conversion and intermediate arithmetic must
  fit the type. Constant overflow is rejected instead of using runtime wrap rules.
- Runtime initializers remain ordinary scalar declarations, evaluated once.
  Reads and runtime aliases refer to stored values, even if the original source
  variable later changes. Calls are not duplicated, and unused initializers are
  retained. Source checking rejects assignment; the adapter also tracks read-only
  bindings defensively. This introduces no new managed allocation or ownership
  runtime, and does not add general source-level owners.

`constants.km` and independently handwritten `constants_oracle.go` compare
**91 values × 16 paths = 1,456 inputs**, plus one entry probe. The values comprise
27 explicit boundaries/shift counts and 64 seeded values. Paths cover all eight
integer widths, boolean constants, aliases, typed unsigned complement, runtime
snapshots, a call initializer, shadowing, supported inferred fixed-width types,
typed-constant dynamic shifts, and a wide untyped intermediate folded back into
int64. The oracle uses Go `const` for pure values and never-reassigned Go locals
for runtime bindings; it is not frontend-generated Go.

The final full non-LSan integration run passes in **4.942s** test-package time
(excluding launcher compilation): generated Go and C++ `-O0`/`-O2` match the
oracle, and Valgrind, ASan and UBSan pass for all three source fixtures. This is
**11,504 input comparisons plus three entry probes**, not a language-completeness
percentage. Existing scalar/update KIR and C++ fingerprints remain unchanged.

The 22 boundary rejections pass, including runtime const writes, boolean const
writes, constant negation/conversion/comparison overflow and zero divisors.
Eight additional tests pair handwritten Go with Kinmokusei: for each fixed-width
type, `(maximum + 1) - 1` must be rejected despite its final mathematical value
fitting. Go's type checker reports overflow; the adapter reports the typed
intermediate outside its range and returns no partial module. Constant folding
therefore cannot conceal intermediate overflow. KIR storage checks confirm that
pure bindings disappear, runtime snapshots remain, the initializer call appears
once, and an unused runtime initializer still executes. Relocation/whitespace
and serialization roundtrip checks pass for all three source fixtures.

Restricted standalone LSan skipped for all three positive controls under ptrace;
those skips do not count as leak-free evidence. The compatible run passed each
deliberate 32-byte leak control (exit 23), then all real workloads with exit zero
and no reported leaks. Package time: **3.514s**; LSan subtests: scalar **0.81s**,
updates **0.94s**, constants **0.68s**. Linux non-PIE instrumentation and separate
ASan/UBSan/LSan gates are unchanged. This is evidence only for the executed scalar
workloads, not arbitrary generated programs or the older owner workloads.

Reproducibility fingerprints:

- Kinmokusei fixture: `sha256:7681aba9188fb2fc82585938ad38423e06dec8e5628c4a63bfd8c5765d6fa9c7`
- Handwritten Go oracle: `sha256:8ec07f5e8eba687e0a286fb1b7382093016016b50e98e830e2439bd5e3bd0bc9`
- KIR: `sha256:b6c9bcefea4cc9489f8fd56a07d4c0dcced59e9a97de008876191da8ae72811d`
- C++ before driver: `sha256:e02796ab9f166825baf7d197411f4c65b2cb6f6ea7bae8aced76094bb632ed6f`

The inspected frontend AST/compiler API file hashes remain those recorded in
K3a; they are not a complete frontend revision fingerprint. Root launcher tests
pass (`0.003s`), and root `go vet ./...` passes. The strengthened unused-initializer
storage assertion is also rerun separately after the full integration run.
Root compiler/KIR-backend production files and the retained Go-to-Nim path are
unchanged; no new root full-suite or implementation-coverage percentage is claimed.

Default machine-width `const x = 1`, global constants, non-scalar bindings,
context-dependent untyped dynamic shifts, frontend CLI integration and the
composed Nim/C route remain outside this increment. Exact typed constants are
connected, not all constant-related frontend constructs. Go syntax stays
**29/87 = 33.3% complete**, **67/87 = 77.0% supported-or-partial reach**.
Temporary task-owned outputs and caches are removed after recording results.

### K3b direct frontend integer updates

The checked Kinmokusei AST adapter now accepts integer identifier `+=`, `-=`,
`*=`, `/=`, `%=`, `&=`, `|=`, `^=`, `&^=`, `<<=`, `>>=`, `++` and `--`.
It resolves the checked declaration identity, then lowers to a typed binary
expression and assignment. Parameters and locals use the same rule. RHS calls
are represented once, and lexical shadowing retains distinct bindings. This
reuses existing KIR arithmetic semantics without adding runtime ownership or
heap allocation. Non-identifier targets remain unconnected; generalized lvalues
will require explicit address/evaluation staging.

`testdata/updates.km` is compared with independently handwritten
`testdata/updates_oracle.go`. The oracle executes native Go update operators,
using concrete generic instantiations for the eight widths; it does not consume
KIR or frontend-generated output. There are 27 explicit boundary/shift-count
values and 64 seeded values, each exercised against all eight widths and all
13 operators: **91 × 8 × 13 = 9,464 inputs**, plus an entry probe. The comparisons
include signed minimum divided/remaindered by minus one, wrapping arithmetic,
unsigned 16-bit multiplication, shifts below/at/above operand width, and full
64-bit outcomes (unsigned results are converted to signed int64 bijectively).
The entry probe checks parameter increment, an RHS call, self-update and an
inner shadowed local. Zero-divisor/negative-shift trap behavior is not added to
this source-level matrix; existing KIR tests cover those backend paths.

Final non-LSan integration run: **pass, 4.025s** for the test package, excluding
launcher compilation. Both the preceding 584-input scalar fixture and the new
9,464-input fixture match handwritten Go through generated Go and C++ `-O0`/
`-O2`. Valgrind, ASan and UBSan pass on both. Sixteen rejection cases pass,
including const mutation, boolean update/increment and mismatched operand types.
Both fixtures preserve exact KIR bytes across relocation/whitespace and JSON
roundtrip. The harness also verifies the expected number of oracle output lines,
so early input termination cannot silently reduce the comparison count.

Restricted standalone LSan skipped at the deliberate-leak control because of
ptrace; this is not pass evidence. A compatible final run passed both positive
controls (32 leaked bytes, expected exit 23), then both real workloads with exit
zero and no reported leaks: **2.362s** package time; scalar LSan **0.80s**, update
LSan **0.69s**. Linux non-PIE instrumentation remains limited to this test variant;
ASan still runs with leak detection disabled. These scalar workloads do not
extend the older owned-storage workload evidence to general source ownership.

Final update fingerprints:

- Kinmokusei fixture: `sha256:b4dab54ad6834949baac56db658b295239148a2987240913678863613c48929a`
- Handwritten Go oracle: `sha256:5bee8cc3cee3237a70b1722b35c57aea80d8b7fff8170340945f437c8ae64f00`
- KIR: `sha256:7df7283235add7fee4d727d0c389a82932a0eb21b38ec51f169092af70388504`
- C++ before driver: `sha256:b418acb8935b1a81d9197b703694cc85c1f91313e4adbb1488d7b2db5bd48c92`

The K3a scalar digests and inspected frontend AST/compiler API file hashes remain
unchanged; those API hashes do not identify the entire frontend revision.
Root launcher tests pass (`0.003s`) and root `go vet ./...` passes. The launcher's
update-fixture C++ compiles warning-clean at `-O2` with exceptions/RTTI disabled;
its object has zero undefined symbols and zero data/BSS. This entry-only smoke
object allows optimization to remove unused helpers; it is not a performance
measurement or proof of strict embedded readiness. Differential executables keep
the evaluator reachable with runtime inputs.

No root compiler, Go-to-Nim or KIR backend production code changed in K3b. The
preceding root full-suite/88.3% implementation coverage remains baseline evidence,
not a new full run or a measurement of the nested module. The composed Nim/C
route, constant bindings, general lvalues and frontend CLI integration remain
pending. Go syntax is unchanged: **29/87 = 33.3% complete**, and
**67/87 = 77.0% supported-or-partial reach**. No Kinmokusei completeness percentage
is inferred from these tests. Task-owned temporary artifacts/caches are removed
after results are recorded.

### K3a initial direct Kinmokusei frontend connection

`integration/kinmokusei` now consumes the existing frontend's checked AST
directly through `CheckFiles`. Neither frontend-generated Go nor the existing
Go-to-KIR adapter participates in this new path. The integration module uses
the frontend's module namespace because its AST/compiler API is internal; the
development launcher selects explicit local checkouts through disposable module
replacements. The standard frontend CLI is unchanged. Broader language support,
a stable public frontend contract and production packaging remain pending.

The source fixture `scalar.km` is independently compared with handwritten
`oracle.go`: 73 values (nine boundaries plus 64 seeded values) × eight selectors
= 584 inputs, plus one zero-argument entry probe. Generated KIR Go and C++ at
`-O0`/`-O2` match. The executed shapes include ordinary functions/calls,
i8/i32/u32 and boolean operations, scalar conversion, constant integer division
and folding, shifts, bit clear, conditionals, local shadowing, assignment and
unused locals. This does not test every mapped scalar width or every frontend
construct. Twelve rejection cases cover invalid source/types and unsupported
adjacent shapes; a relocation/whitespace check preserves exact KIR bytes.

Final non-LSan integration tests pass (`1.432s`, excluding launcher/toolchain
compilation). Valgrind, ASan and UBSan pass with the earlier documented compiler
versions/options; ASan still has leak detection disabled and is not used as an
LSan substitute. The CLI's emitted C++ also compiles to an object with no
undefined symbols. This object smoke check does not apply the strict target
profile's work/recursion/stack gates or establish embedded readiness. The
frontend -> KIR -> Go -> Nim -> C composition is not tested in this increment.

Standalone PIE LSan failed without diagnostics or stdout in both restricted
and unrestricted workload executions. An independent `int main(){return 0;}`
probe, compiled with Clang 14 and standalone LSan, then exited zero on three
of six PIE runs and segfaulted on three; all six non-PIE runs exited zero in
the unrestricted environment. This implicates the instrumentation/runtime
configuration, but does not identify its precise internal cause or retroactively
turn the failed runs into passes.

For this integration test's Linux LSan variant only, `-fno-pie -no-pie` now
supplement the existing leak-sanitizer flags. A mandatory positive control
deliberately leaks 32 bytes and must report that leak with exit 23. The control
passed, followed by all 584 inputs plus the entry probe with exit zero and no
reported leaks (`0.835s` test package, LSan subtest `0.59s`, excluding launcher
compilation). Normal C++ emission and release flags are unchanged. Other suites'
historical PIE LSan failures are not claimed fixed by this scoped adjustment.

Reproducibility fingerprints:

- Fixture: `sha256:f7c5571bcc4f5805f27ae36072c0305cd8d7293703e3997f3ca864e795a40a6c`
- KIR: `sha256:43b1c74051c4858c432cb331337ef057ca2195087fa298c58b1f6c325c66ba22`
- C++ before the test driver: `sha256:d1a3dc94e4a130214fb4b9b124eae1de29bde2603172d2d6ceeb7b9d8f3fe9f3`
- Frontend `internal/ast/ast.go`: `sha256:e8d988a76c6f692f4a2670905e0ce36ce691270fa520145166d613620fca4dab`
- Frontend `internal/compiler/compiler.go`: `sha256:4863aeb34952d1cf79f931ab848e738cb7d2a4c02d73e4f1f52d827c4f322485`

The last two identify inspected API files, not the entire frontend revision.
A transient frontend build failure (a referenced constraint method was not yet
present) occurred during overlapping frontend changes; the method subsequently
appeared and later checks passed. This work did not edit frontend files or
substitute a checker. Earlier adapter fixture assumptions (`Result` as a
function name, source `bool`, and always-present conversion type metadata)
were corrected against the real frontend contract before success was recorded.

Root `go vet ./...` and launcher tests pass; cancellation leaves no private
temporary entries and does not edit module files. Coverage-report tests pass
in `10.605s`. Focused existing compiler/ownership-validation/Go-to-Nim route
regressions pass (`22.681s` compiler, `0.007s` KIR). The preceding K2h full-suite
and `5712/6470 = 88.3%` production implementation measurement remain the latest
full baseline, not a new full run or coverage measurement of this nested module.
The new module must be tested explicitly as shown in
[kinmokusei-frontend-bridge.md](kinmokusei-frontend-bridge.md).

Go-to-Nim syntax stays 29 supported plus 38 partial out of 87: 33.3% complete,
77.0% reach. Initial Kinmokusei connection has no invented completeness
percentage. Task-owned outputs, probes and caches are removed after recording
the results; tests, fixtures and these fingerprints remain reproducible.

### K2h local multi-name and grouped declarations

Checked Go local `var` specifications now lower through the same typed staging
as parallel assignment. All initializers of a specification are evaluated
before its bindings begin; grouped specifications execute in source order.
Uninitialized bindings retain native zero initialization. Blank declarations
create no binding, but an explicit initializer is still evaluated. Seven
normalization pairs check equivalence to existing statements, including
shadowing, blank initializers, zero declarations and an empty declaration group.
Multi-result initialization still requires a separate KIR result model.

The independent handwritten declaration fixture is run for 81 values across
10 selectors: 810 inputs through handwritten Go, generated KIR Go, C++ at
`-O0`/`-O2`, and the retained checked-Go -> Nim -> C route (`--mm:none`). Its
first Nim build exposed blank identifiers incorrectly emitted as real local
variables, causing a duplicate definition. Nim local declaration lowering now
reuses assignment staging for initialized multi-name/blank specifications and
omits zero-initialized blanks. This also prevents an earlier new binding from
capturing a later initializer's outer-variable reference. The same workload
then passed on all four routes. There are no fixture-name checks in production.

Valgrind, ASan and UBSan pass the C++ workload using the K2g toolchain and flags.
Standalone LSan initially skipped under ptrace, then passed in a compatible
targeted run (`4.880s`, LSan subtest `0.28s`, exit zero). This result does not
resolve the different K2g workload's earlier diagnostic-free crash. Two separate
failure cases check that blank/grouped declaration division by zero still
panics in handwritten/generated Go and traps in C++ at both optimization
levels; these failure cases are not Nim panic/recovery evidence.

- KIR: `sha256:3148f30b0606ace95a013763b39ff9f3f07c57ac704496b6266d9f8d71900343`
- C++: `sha256:1267b34f418a0f7fb95b6aa3d3cf3ee91061bfd5668fc4fdf49f3412e9cff618`

The full cross-package-coverage non-LSan regression passed: compiler `500.886s`,
ownership `29.411s`, KIR `58.475s`. `go vet ./...` passed; coverage-report tests
passed in `8.990s`. The existing 1,296-input assignment matrix was also rerun,
and preparation artifact parity now covers eleven fixtures. Temporary outputs
and caches are removed after verification; source tests and this record remain.
The final reporter measured `5712/6470 = 88.3%` merged production AST-statement
coverage. The fixed 39-fixture workload remains `1535/1650 = 93.0%`, with 86/86
accepted-feature catalog entries. These are separate implementation/workload
metrics, not source-language completeness percentages.

This extends checked-Go-to-KIR and retained Go-to-Nim lowering, not a Kinmokusei
source parser. Kinmokusei frontend-to-KIR mapping and actual Kinmokusei
source-to-executable acceptance remain required and unimplemented. Go-to-Nim
syntax progress stays 29 supported plus 38 partial out of 87 (33.3% complete,
77.0% reach); the declaration workload is not added to the fixed language or
39-fixture workload denominator.

### K2g simultaneous scalar assignment

The checked source adapter stages RHS evaluations before any target write, then
writes targets left to right. Tests cover swaps, three-way rotation, repeated
targets, mixed new/existing `:=`, initializer/block shadowing, bool and every
fixed-width integer type, destination-typed literal temporaries, and typed
scalar blanks. Stable synthetic identities do not depend on source offsets.
This is a general lowering rule over checked bindings, not fixture recognition.
An explicit scalar `discard` operation retains evaluation, with validation and
ownership-effect checks on both backends. No heap allocation or user-managed
lifetime is introduced by parallel scalar assignment.

`TestKIRScalarAssignmentSourceDifferential` runs 81 values (17 boundaries plus
64 seeded values) across 16 paths: 1,296 inputs, not 1,296 language features.
Handwritten Go, generated KIR Go and C++ `-O0`/`-O2` agree byte for byte.
The same input/output comparison also passes the retained checked-Go -> Nim -> C
path with `--mm:none`; it does not pass through KIR Go before Nim, so this is
not evidence of an integrated composed backend. Preparation artifact parity
now covers ten fixtures. Existing single-assignment output remains unchanged.

`TestKIRScalarAssignmentFailuresMatch` separately checks three discarded
arithmetic failures: zero division in a single blank assignment, zero division
in a parallel blank assignment, and a negative shift in a parallel blank.
Handwritten/generated Go panic; generated C++ explicitly traps at `-O0`/`-O2`
on Linux AMD64. This preserves failure rather than silently dropping the
evaluation; it does not establish Go `recover` semantics in C++.

Valgrind, ASan and UBSan pass the 1,296-input C++ workload (exit zero, no
reported error). Toolchain: Go 1.23.5, Nim 2.2.10, GCC/G++ 11.4.0, Clang 14.0.0,
Valgrind 3.18.1, Linux AMD64. C++ uses `-Wall -Wextra -Werror`, no exceptions or
RTTI, frame pointers; ASan is `-O1` with `detect_leaks=0:halt_on_error=1`, UBSan
is `-O1` with no recovery, Valgrind is `-O0` with full leak checking and error
exit 99. These scalar tests do not certify general owned-container safety.

Standalone Clang LSan (`-O0`, `LSAN_OPTIONS=exitcode=23:verbosity=1`) first
skipped because ptrace prevents its checks. The first compatible execution
then failed with a diagnostic-free segmentation fault and no output; its
cause is unresolved and it is not counted as a leak-free pass. An identical
compatible repeat passed all 1,296 inputs (`4.712s`, LSan subtest `0.53s`, exit
zero). The repeat is positive workload evidence, not evidence that the earlier
failure has been fixed or that LSan execution is consistently reliable.

Artifact digests, unchanged across the failure and repeat:

- KIR: `sha256:38103f3146e823da12d808ff7b6d1b7e8e23602d529100fe3267df15b4bab995`
- C++: `sha256:895d1a615805c73bca7259dc9b48eb35ff06661ea42eae258aa6ec011f01818a`

Index/field/pointer targets, multi-result calls, multi-name `var`, generic/raw
owner discard, loops and general machine-width types remain outside this
increment. Direct C can consume the normalized identifier-assignment subset
through existing scalar rules (structural adapter/emitter checks); it still
rejects `discard`, lexical blocks and branch returns. The new native matrix is
not Direct-C evidence.

The final full non-LSan regression with cross-package coverage passed: compiler
`470.005s`, ownership `26.127s`, KIR `53.474s`. A preceding package-local coverage
run also passed (`437.225s`, `25.188s`, `51.181s`); its differently instrumented
coverage is not the final metric. The added Nim comparison and focused Direct-C
boundary check passed, `go vet ./...` passed, and coverage-report tests passed
in `8.141s`. The reporter's final merged production AST-statement result is
`5697/6461 = 88.2%`, not a Go-language completeness percentage.

Go-to-Nim syntax remains 29 supported plus 38 partial out of 87: 33.3% complete,
77.0% reach, 20 unsupported. Upstream contracts remain 6 supported plus 27
partial out of 82: 7.3% complete, 40.2% reach. The fixed 39-fixture workload is
still `1535/1650 = 93.0%`, with 86/86 accepted-feature catalog entries. New KIR
assignment cases are not added to these separate language/workload denominators.
Temporary test artifacts and caches are cleaned after verification; source
oracles, tests, exact digests and this result record remain in the project.

### K2f Direct-C++ source preparation

Direct-C++ builds now use checked Go-to-KIR preparation without calling the
Nim source emitter. They still execute parsing, Go type checking, source and
ownership-manifest audits, freestanding restrictions, work-budget checks, and
ABI preparation. A KIR lowering/validation failure is returned explicitly;
there is no fallback to Nim or unchecked native emission. Native C++ emission
and its symbol/state checks are unchanged. Legacy `CompileDir`, Nim-backed
builds, and Direct-C preparation retain their former path.

`TestSourceOutputPreservesCheckedArtifacts` verifies nine fixtures: the five
original scalar cases and the return, else-if, initializer and integer-update
workloads. KIR, freestanding IR, ABI manifest, C header and Go facade bytes
match the Nim-preparation route exactly. Common report fields, including work
bounds, also match; only the source-route metadata differs. Direct-C++ reports
now identify `sourcePreparation: "checked-go-to-kir"` and omit the irrelevant
`nimTarget`. `TestDirectCPPBuildDoesNotRequireNim` builds with a failing Nim
executable placed first on PATH and verifies no Nim source or cache is emitted.

Seven existing rejection fixtures check that import/build-tag restrictions,
runtime-dependent types, recursion, operation limits, function literals and
freestanding ownership-manifest rejection remain identical across preparations.
Separate invalid-source cases preserve parsing and type errors. Invalid output
modes and non-freestanding KIR preparation fail closed; the fixed-array/struct
fixture remains accepted by Nim and rejected by KIR. These are routing and
validation tests, not newly supported source-language features.

The 10,504-input handwritten Go / KIR Go / C++ workload passes through the new
production route at `-O0` and `-O2`, Valgrind, ASan and UBSan. Its KIR and C++
digests remain exactly those in K2e below, confirming that this change removes
discarded preparation work rather than changing generated scalar logic.
Standalone LSan first skipped under ptrace, then passed a compatible targeted
rerun (`3.611s`, including LSan `0.22s`, exit zero). The initial skip remains
explicit; this pass is specific to the integer-update workload.

The full non-LSan regression passed: compiler `476.700s`, ownership `32.187s`,
KIR `62.540s`. `go vet ./...` passed, and the coverage-report regression passed
in `22.492s`. These full-suite timings include other work and are not used to
estimate the preparation speedup below.
The reporter measured `5661/6425 = 88.1%` merged production AST-statement
coverage. Go-to-Nim syntax remains 29 supported plus 38 partial out of 87
(33.3% complete, 77.0% reach); upstream contracts remain 6 supported plus 27
partial out of 82 (7.3% complete, 40.2% reach). The fixed 39-fixture workload
remains `1535/1650 = 93.0%`, with 86/86 accepted-feature catalog entries.
No syntax-completeness increase is attributed to the preparation change.

#### Preparation benchmark, not end-to-end build speed

`BenchmarkSourcePreparation` compares the retained Nim-source preparation
against KIR-only preparation on generated scalar source with 1, 32 or 128 helper
functions plus `Result`. Each iteration freshly reads, parses, checks, audits
and lowers source; there is no parsed-module/IR cache. Filesystem caches are
warm. The benchmark excludes compiling the benchmark/compiler executable, native C++
compilation/linking, running Nim, and running generated programs. It is not
cold-build or KIR -> Go -> Nim -> C performance evidence.

Environment: Go 1.23.5, Linux AMD64, Ryzen 5 5600H, `GOMAXPROCS=1`. Each result
is the median of five sequential batches of 30 preparations. Other project
test suites were not running during measurement. Times are descriptive samples,
not a latency guarantee or statistically established cross-machine speedup.
Allocated bytes are cumulative Go heap allocation per operation, not peak RSS.

| Helpers | Nim preparation median ns/op | KIR-only median ns/op | Time reduction | Allocated bytes/op, Nim -> KIR |
| ---: | ---: | ---: | ---: | ---: |
| 1 | 266018 | 171651 | 35.5% | 116844 -> 60875 |
| 32 | 2947301 | 2420774 | 17.9% | 1418073 -> 1194764 |
| 128 | 11756691 | 10094283 | 14.1% | 5669017 -> 4963620 |

The five-batch time ranges (Nim / KIR, ns/op) were `261941–282834 /
168974–195587`, `2900334–3156557 / 2392194–2512417`, and `11581636–12021959 /
9998236–10119623`. Median allocation counts were `897 -> 543`, `12396 -> 8470`,
and `48004 -> 32886`. KIR byte counts were identical between modes (`2403`,
`59718`, `237431`); discarded Nim source bytes (`8162`, `19545`, `55887`) become
zero. The benchmark run passed in `4.326s`; that suite duration is not a
single-build measurement.

Reproduce the preparation measurement from the project root:

```sh
GOMAXPROCS=1 go test ./internal/compiler -run '^$' \
  -bench '^BenchmarkSourcePreparation$' -benchtime=30x -count=5 -benchmem
```

The composed Nim C-output route remains unintegrated. End-to-end cold/native
build measurements and explicit cache-policy measurements are still required
before making claims about its compilation time. No runtime-speed improvement
is claimed from this preparation-only change.

### K2e integer updates and promotion-safety baseline

Bare fixed-width integer-variable targets now accept the eleven compound
assignments and increment/decrement. The checked source adapter normalizes them
to typed binary expressions and ordinary assignments, without a new update
runtime. KIR's bit-clear operator `&^` is validated for compatible integer
operands and emitted as Go bit clear or C++ width-preserving AND/complement.
Array/index/field/dereference targets, floats, strings, parallel assignment and
general machine-width integers remain outside this increment. Richer addressable
targets need exactly-once address evaluation rather than textual rewriting.

`TestKIRScalarUpdateSourceDifferential` compares 10,504 stdin-fed cases:
101 values × eight signed/unsigned integer widths × 13 operations. The values
include integer boundaries, exact-width/oversized shift counts, and 64 seeded
random values. The handwritten Go fixture executes the actual compound syntax;
its full-width numeric outputs are compared with KIR-generated Go and C++ at
`-O0` and `-O2`. A named int8 type is included. This is an input matrix, not
10,504 language features. The production freestanding object passes its symbol
and mutable-state gates. `TestScalarUpdateNormalization` separately checks 39
serialized-statement equivalents across ordinary, initializer and shadowing
block contexts; these are structural checks, not additional native inputs.

The expanded workload initially failed UBSan: `65535 * 65535` in the common
16-bit multiplication helper promoted unsigned operands to signed `int` before
truncation. Normal optimized/unoptimized result comparisons had passed, so they
were insufficient evidence. The fix uses an unsigned common working type of
at least `unsigned` for addition, subtraction, multiplication, negation and
left shift, then truncates to the target width. Signed-right-shift fill also
uses an unsigned complement. A separate constant-evaluation regression pins
16-bit multiplication and wraparound and 64-bit multiplication. No runtime
allocation, reference counter or ownership analysis was added by this fix.

After correction, all 10,504 cases passed Valgrind, ASan with leaks disabled,
and UBSan with recovery disabled (`5.74s` for the focused success test, including
`0.78s`, `0.19s`, and `0.54s` for those respective subtests). Standalone LSan
first skipped with the ptrace diagnostic; a compatible targeted run then passed
all inputs (`5.763s`, including LSan `0.34s`, exit zero). The failed pre-fix
UBSan run and restricted LSan skip are retained here rather than relabeled.
These scalar tests do not independently certify hosted owner cleanup.

The tested final source-update artifact digests are:

- KIR: `sha256:8ed9a87c37627e94f7e070c367671410b007255201f771b2184986ea2073b69b`
- C++: `sha256:9a4bad57aad381c527b048f5f5ba6e4002f724345cccc6996e838f9d95803cc9`

`TestKIRScalarUpdateFailuresMatch` additionally checks `/= 0`, `%= 0`, and
both shifts with a negative count. Handwritten Go and generated Go report the
same recovered panic categories; C++ terminates with its explicit trap signal
at `-O0` and `-O2` on Linux AMD64 (`4.66s` focused test). This proves rejection
of invalid arithmetic inputs, not general Go panic/recover compatibility in
C++. That historical run disabled core dumps for expected traps. Current tests
require dedicated normal observer exits rather than hardware faults, without
core-dump suppression; see
[non-faulting guard verification](koichiro-compiler-verification.md#non-faulting-native-guard-and-failure-event-verification).
Adding unused probe
functions also exposed a build failure under `-Werror=unused-function`; internal
generated functions now carry `[[maybe_unused]]`, retaining validation and
internal linkage rather than hiding unused source from the compiler.

The five original scalar fixtures still produce `682`, `1`, `97553`, `15` and
`177` (`TestDirectCPPMatchesHandwrittenGoMatrix`, focused rerun `38.482s`). Their
KIR digests are unchanged. Their C++ text necessarily changes with the common
integer helpers and internal-function attributes; the earlier K1 table below
retains pre-K2e C++ digest prefixes. The current C++ SHA-256 values are:

| Fixture suffix | Result | C++ SHA-256 |
| --- | ---: | --- |
| `direct_c` | 682 | `000c8bf0dc1e44ab31a95635ffe191edcee504127c7de330f325ea211c1771ed` |
| `direct_c_bool` | 1 | `8427413caa3e1b0b8e7b357e5349260da2772740efc065656cbd9ee13367ef01` |
| `direct_c_signed` | 97553 | `5ee0e136ace571338b26ca21c7328568306aac910fb808d10cdcc6e629a4df1d` |
| `direct_c_locals` | 15 | `e6f06b6283cb73a6c8368b0312d3a0b4f860575a2afd2eb503d7f2ac434f3d98` |
| `direct_c_if` | 177 | `436b822f95501579299707c7851b9c8371479d7798f750f5224a08ad323db725` |

The compiler/tool versions and sanitizer options are unchanged from K2d below.
The full non-LSan regression passed: compiler `536.069s`, ownership `36.551s`,
KIR `68.234s`. `go vet ./...` passed; the coverage-report regression passed in
`26.240s`. This includes the existing Go-to-Nim and hosted-ownership gates;
standalone LSan evidence remains the separate targeted workload above.
The reporter measured `5630/6409 = 87.8%` merged production AST-statement
coverage. Go-to-Nim syntax remains 29 supported plus 38 partial out of 87
(33.3% complete, 77.0% reach). Upstream contracts remain 6 supported plus 27
partial out of 82 (7.3% complete, 40.2% reach); the 39-fixture workload remains
`1535/1650 = 93.0%`, with 86/86 accepted-feature catalog entries. These are
separate denominators, not KIR-to-C++ language-completeness percentages.
Neither these suite timings nor sanitizer success is a runtime or compilation
speed benchmark. The Go-to-Nim syntax, upstream-contract and 39-fixture workload
denominators remain separate from the new KIR evidence. The retained Nim route
is not replaced, and composing KIR -> Go -> Nim -> C remains future integration.

### K2d lexical scope and initializer baseline

The checked source adapter now uses deterministic keys for Go variable objects,
reserving parameters (even unused ones) before AST-ordered local declarations.
This preserves shadowing without depending on source offsets or addresses.
An explicit KIR `block` contains an initializer and its conditional, or an
ordinary source block. Both emitters, scope/type validation, return analysis,
ownership inference, moved-state propagation and statement accounting traverse
that body. Non-block operations cannot hide executable statements in `body`.

`TestKIRIfInitializerSourceDifferential` compares 584 inputs (73 boundary/seeded
signed values by eight selectors) against handwritten Go. Generated KIR Go and
C++ at both `-O0` and `-O2` agree. Cases include outer-value reads in shadowing
initializers, distinct initializer bindings along else-if chains, else-branch
visibility, restoring outer bindings after the if, unused shadowed parameters,
assignment initializers, nested explicit blocks and all-path returns. A later
initializer divides by the selector: a preceding zero case must prevent its
execution. Production freestanding object generation and symbol/state gates
also pass. Direct C retains its explicit rejection of `block`.

`TestOwnedScopeDifferentialAndNativeSafety` separately compares 788 runtime
inputs over nine scalar payload types with an independent handwritten Go
program. Its plain C++ harness asserts three allocations per case, at most two
live simultaneously, and zero live after normal/early return. The peak bound
detects incorrectly retaining the first inner owner until function exit.
Instrumented executables use the normal allocator. This tests deterministic
C++ cleanup; it makes no claim about Go GC release timing.

Both workloads passed Valgrind, ASan with leak detection disabled, and UBSan
with recovery disabled. A restricted standalone LSan run skipped both workloads
with the explicit ptrace diagnostic. Compatible targeted reruns then passed:
owned scope `5.808s` including LSan `0.90s`; source initializers `5.272s` including
LSan `0.29s`. These are test elapsed times, not compiler latency benchmarks.
The targeted runs exited zero and compared every input. Earlier skips/failures
in other workload records are unchanged.

Tool versions for this increment: Go 1.23.5, GCC/G++ 11.4.0, Clang 14.0.0,
Valgrind 3.18.1, Linux AMD64. The retained Nim regression uses Nim 2.2.10.
Sanitizer options: `ASAN_OPTIONS=detect_leaks=0:halt_on_error=1`,
`LSAN_OPTIONS=exitcode=23:verbosity=1`, `UBSAN_OPTIONS=halt_on_error=1`;
native builds use `-fno-sanitize-recover=all` when instrumented.

Rejection tests cover escaped block-local references, use after a block consumes
an outer owner, consumption of a borrowed owner inside a block, hidden owners
without hosted policy, malformed block fields, missing returns and statements
after a returning block. Source `++`/`--`, parallel assignment and
expression-statement initializers remain outside this profile; representative
valid Go shapes are rejected. Identity encoding remains stable under whitespace
changes. This is not complete Go initializer or control-flow support.

The full non-LSan regression passed: compiler `508.921s`, ownership `39.316s`,
KIR `74.908s`. The coverage-report regression passed in `14.317s`; `go vet ./...`
also passed. Standalone LSan evidence is the separate targeted run above.
The reporter measured `5584/6365 = 87.7%` merged production AST-statement
coverage. Go-to-Nim syntax remains 29 supported plus 38 partial out of 87
(33.3% complete, 77.0% reach); upstream contracts remain 6 supported plus 27
partial out of 82 (7.3% complete, 40.2% reach). The unchanged 39-fixture workload
is `1535/1650 = 93.0%`, and the accepted-feature catalog is 86/86. None is a
KIR-to-C++ completeness percentage.
The retained existing Go-to-Nim path is covered by this regression, but the
planned composed KIR -> Go -> Nim -> C route has not yet been wired or tested.
Its build-time requirement and the C++ runtime-efficiency requirement are
documented in [kir.md](kir.md); neither has measured performance-parity evidence.

### K2c else-if baseline

The checked Go adapter now recursively lowers `else if` as a conditional inside
the preceding false branch. Neither the KIR schema nor the Go/C++ emitters need
a separate chain operation. Conditions are not hoisted or flattened.

`TestKIRElseIfSourceDifferential` compares 438 runtime inputs (73 signed values
and six selectors) through handwritten Go, source-lowered KIR Go, and generated
C++ at `-O0` and `-O2`. The workload includes assignment chains, an omitted final
else followed by a return, all-returning chains, nested chains, and independent
same-named locals in sibling branches. One later condition divides by the
selector; a preceding zero-selector branch must prevent that condition from
executing. This checks false-path evaluation rather than just final syntax.

The full 438-input workload also passes Valgrind, ASan (leak detection off), and
UBSan (recovery disabled). Standalone LSan initially reported the explicit
`ptrace` limitation. A separate targeted run without that execution restriction
passed all 438 inputs (`3.772s`, including `0.19s` for the LSan subtest). The
earlier restricted run remains a skip; this new pass evidence is specific to
the else-if workload and does not retroactively clear other skipped or failed
LSan workloads. These scalar artifacts do not add managed storage.
The preceding 292-input branch-return workload now uses
the same native-safety test harness as well as the two optimization levels.

`TestElseIfNormalizesToNestedFalsePath` verifies byte-identical serialized
statements for chain/nested-block equivalents at depths 1, 2, 8, and 32.
At this baseline, `TestElseIfStillRejectsInitializers` verified rejection of
initializers at the head, middle, and tail. K2d replaces it with lexical-scope
acceptance checks and separate rejection of still-unsupported initializer shapes.
Direct C can consume normalized assignment-only chains through its existing
nested-if emitter; its branch-return rejection is unchanged. The Direct C
assignment check is an adapter/emitter check, not a new native differential
workload. Go-to-Nim syntax and the fixed 39-fixture workload denominators are
unchanged; KIR source shapes are tracked separately in the support matrix.

The final Go 1.23.5 non-LSan coverage regression passed for `internal/compiler`
(`456.936s`), `internal/ownership` (`27.279s`), and `kir` (`46.213s`). The
coverage-report regression passed in `18.722s`, and `go vet ./...` passed.
Merged production AST-statement coverage is `5508/6284 = 87.7%`. The separate
targeted else-if LSan pass is recorded above. Go syntax remains 29 supported
plus 38 partial out of 87 (33.3% complete, 77.0% reach); upstream contracts
remain 6 supported plus 27 partial out of 82 (7.3% complete, 40.2% reach).
The fixed Go-to-Nim workload remains `1535/1650 = 93.0%`, with 39 fixtures and
86/86 catalog entries. None of these figures is a C++ completeness percentage.

### K2b branch-return baseline

The source adapter now preserves value returns inside explicit `if`/`else`
blocks. KIR validates both early exits with a continuing path and nested
conditionals whose branches all return. A function must return a value on every
path, and statements after unconditional termination are rejected. Ownership
joins include only continuing paths: consuming an owner before returning does
not falsely consume that owner on a different path; a consume on a continuing
path still forbids later reuse. Both generated targets execute these shapes.

- `TestKIRBranchReturnSourceDifferential` compares 292 runtime inputs through
  handwritten Go, Go-source-lowered KIR Go, and generated C++ at `-O0` and `-O2`.
  Inputs combine nine signed boundaries with 64 deterministic pseudorandom
  `int32` values and four branch selectors. The production build also produces
  the freestanding object through its symbol/state gates. This runtime matrix
  does not claim a new generated-Nim differential fixture.
- `TestOwnedBranchReturnDifferentialAndNativeSafety` compares 788 inputs across
  nine scalar payloads against a separate handwritten Go implementation. Its
  three execution paths cover transfer in a returning branch, replacement with
  destruction of the unreturned owner, and transfer after a non-returning
  branch. Plain C++ records the expected one or two allocations on each path
  and zero live allocations afterward. Valgrind, ASan, and UBSan pass; the
  instruments use the normal allocator without counter overrides.
- Five malformed/unsafe cases are rejected by both emitters. Additional
  symmetric then/else and nested-join checks distinguish returning paths from
  continuing consumed paths. KIR round-trip encoding remains deterministic.
- The new comparison conditions exposed Clang's warning for doubly
  parenthesized equality in `if`. The C++ emitter now avoids that redundant
  pair based on the expression operation, without suppressing warnings.

Standalone LSan initially exited with a diagnostic-free segmentation fault in
the owned suites. Isolated reruns of both suites reported the explicit `ptrace`
limitation; a minimal handwritten C++ allocate/delete control also failed with
the same thread-suspension limitation. No LSan leak-free claim is made. The
initial crash remains recorded, not reclassified as a successful test; the
current runner cannot provide reliable LSan evidence.

The final Go 1.23.5 coverage-instrumented regression passed for
`internal/compiler` (`502.630s`), `internal/ownership` (`28.878s`), and `kir`
(`49.069s`) with standalone LSan separated. The coverage-report regression
passed in `11.661s`, and `go vet ./...` passed. The merged production
AST-statement count is `5504/6281 = 87.6%`. The fixed Go-to-Nim workload count
remains `1535/1650 = 93.0%`, with 39 declared fixtures and 86/86 catalog entries.
Go syntax remains 29 supported plus 38 partial out of 87 (33.3% complete,
77.0% implemented reach); upstream contracts remain 6 supported plus 27 partial
out of 82 (7.3% complete, 40.2% implemented reach). These are not C++ completeness
percentages, and the new runtime input matrices do not increase those counts.

The K2b increment did not implement source `if` initializers, `else if` syntax,
multiple results, loops, or general source ownership. K2c connects else-if as
described above. Direct C retains its own rejection
of branch returns. [kir-support-matrix.md](kir-support-matrix.md) tracks the
accepted shapes separately from feature names and from Go-to-Nim coverage.

### K2a ownership baseline

The new concrete owner is exercised by
`TestOwnedScalarDifferentialAndNativeSafety`: 788 runtime-fed cases across
`bool` and signed/unsigned 8/16/32/64-bit payloads, including integer boundaries,
deterministic pseudorandom inputs, and both branch outcomes. Separate handwritten
Go, generated Go, and generated C++ outputs match exactly. Inputs arrive through
standard input, so emitted code cannot fold the checks to a fixed expected result.

The same generated ownership operations handle creation, repeated borrowing,
callee returns, forwarded transfers, replacement of live owners, branch-local
owners, and reinitialization after transfer. In the plain C++ run every case
records four allocations and zero surviving allocations afterward; static checks
reject copying and require nonthrowing moves. Instrumented runs use the default
allocator, without the test's allocation-counter overrides. Valgrind (all leak
kinds treated as errors), ASan, and UBSan pass. Standalone LSan builds and runs
but reports the runner's `ptrace` limitation: this is a skip, not leak-free proof.

Twenty-one malformed/unsafe module cases are rejected by validation and both
emitters. Additional checks cover unchecked generic owner specialization,
nested borrow/consume conflicts in either operand order, and recursive-call
consume inference under reversed function declaration order. Inference uses a
monotone fixed point over data flow, not fixture-specific names or constants.

On the preceding K2a tree, Go 1.23.5 coverage-instrumented regression runs passed for
`internal/compiler` (`443.788s`), `internal/ownership` (`24.783s`), and `kir`
(`34.169s`), with LSan separated. The coverage-report regression passes
(`9.229s`) and `go vet ./...` reports no findings. The independent targeted
owned-scalar run also attempted LSan and recorded the skip described above.
Merged production AST-statement coverage is `5482/6270 = 87.4%`.

This evidence covers one concrete hosted owner model, not all Go pointers,
aggregates, foreign resources, or strict freestanding ownership. The 788 inputs
are reported separately from the 39 source-language differential fixtures and
do not increase Go-syntax or upstream-contract coverage numerators.

### Combined results and preceding toolchain evidence

| Gate | Result | Evidence |
| --- | --- | --- |
| Upstream product Go compatibility alignment | Reported | The currently labeled OnsenTamago registry snapshot is verified at 82 contracts; 6 supported + 27 partial = `33/82 = 40.2%` implemented reach, with 49 unsupported; complete-contract coverage is `6/82 = 7.3%`. JSON and canonical CLI names are product-neutral; the current name is display metadata and a deprecated CLI alias only |
| OnsenTamago Go toolchain matrix | Pass with documented environment boundary | Go 1.23.5 passed every current non-LSan gate. Go 1.27.1 passed current `go vet`, the affected F2b direct-C equality/native-safety gates, the fixed coverage-report regression, the live 82-contract registry check, and standalone LSan evidence for all five direct-C fixtures after its preceding full non-LSan baseline. Go 1.23 runner-side `ptrace` interference remains an explicit LSan skip, and Go 1.26.0 retains the preceding full non-LSan baseline. Module-selected semantics is propagated through type checking, generated Nim, and the profile report |
| Go baseline and generated backend differential tests | Pass | All declared differential gates passed in the current Go 1.23.5 full run; the affected F2b gates also passed under Go 1.27.1. Each F2b fixture requires handwritten Go, generated Nim, and IR-generated C to agree; non-F2b standalone LSan limitations are documented separately |
| Go 1.23 common-syntax breadth | Reported | 29 supported + 38 partial out of 87 fixed capability families: `67/87 = 77.0%` implemented reach; fully supported alone: `29/87 = 33.3%`; 20 remain unsupported |
| Handwritten Go differential-workload coverage | Pass | `1535/1650 = 93.0%` AST-statement coverage across the 39 declared P0/P1/freestanding fixtures; source-AST counting is stable across supported Go toolchains |
| Translator, ownership, and KIR Go implementation coverage | Pass | `5712/6470 = 88.3%` production AST-statement coverage from merged compiler, ownership, and KIR execution ranges on the K2h tree; testdata and standalone LSan are excluded from this implementation-only denominator |
| Accepted P0/P1 feature catalog | Pass | `86/86 = 100.0%` declared syntax capability groups have named differential-fixture evidence; the fixed denominator is the project profile, not the complete Go language |
| Declared generated-backend differential set | Pass | `39/39` independent-oracle fixtures matched; this includes the F1 Go/Nim object harness and F2b unsigned, boolean, signed arithmetic/division/shift, local-statement, and conditional Go/Nim/direct-C triple comparisons and is 100% of the declared fixture set, not a whole-Go-language percentage |
| Ordered `min` / `max` | Pass | Independent handwritten Go and generated Nim agree for fixed-width signed and unsigned numbers, floating point, strings, named integer types, NaN propagation, signed zero, and left-to-right argument evaluation; strict profiles charge the comparison work and reject strings without a configured comparison-length bound |
| Byte-slice `clear` | Pass | Independent handwritten Go and generated Nim agree for shared-backing alias mutation, zeroing of the visible range, retained length/capacity, and nil no-op behavior; strict profiles charge `maxSliceBytes` and generated/runtime artifacts pass the native-safety matrix below |
| Byte-slice `copy` | Pass | Independent handwritten Go and generated Nim agree for distinct storage, both overlap directions, byte-slice and raw-byte string sources including invalid UTF-8, shorter source/destination, nil slices, returned counts, discarded results, left-to-right exactly-once operand evaluation, and local defined types; both paths avoid temporary allocation, and strict work is bounded by `maxSliceBytes` |
| Byte-slice `append` | Pass | Independent handwritten Go and generated Nim agree for byte-element, slice-spread, and raw-byte string-spread append within capacity or through growth, including invalid UTF-8, forward/backward slice overlap, nil/empty and defined operands, original descriptor length, alias visibility/separation, multiple elements, and left-to-right exactly-once evaluation; strict fixed backing enforces `maxSliceBytes`, pins spread work at 111 operations for the documented profile, and rejects budget 110 |
| Byte-slice full slicing | Pass | Independent handwritten Go and generated Nim agree for `slice[low:high:max]` length/capacity, backing aliasing, nil and defined slices, capacity-limited append growth, omitted low/high bounds, and left-to-right exactly-once evaluation; `low > high`, `high > max`, and `max > cap` fail before access, and strict bounded execution adds no slice allocation |
| Byte-slice composite literals | Pass | Independent handwritten Go and generated Nim agree for empty non-nil, positional, keyed/implicit-index, zero-filled, defined-type, independent-backing, and source-order value evaluation behavior; strict profiles reject static length 6 against `maxSliceBytes: 5`, pin length-4 work at 73, and reject budget 72 |
| String slicing | Pass | Independent handwritten Go and generated Nim agree for raw-byte two-index slicing, invalid and partial UTF-8, empty ranges, defined strings, omitted bounds, and left-to-right exactly-once evaluation; negative low, low above high, and high above byte length fail before copy. Strict targets reject dynamic string slicing until the schema supplies a maximum byte length |
| String indexing | Pass | Independent handwritten Go and generated Nim return raw `byte` values for ASCII, each UTF-8 encoding byte, invalid bytes, and defined strings with source-before-index evaluation; negative and equal-to-length indexes fail before access. Strict work is constant, pinned at 5 operations, and budget 4 is rejected |
| String byte length | Pass | Independent handwritten Go and generated Nim agree that `len(string)` returns stored byte length for empty, ASCII, multibyte UTF-8, invalid bytes, defined strings, and a once-evaluated source; no decoding or allocation occurs. Strict work is pinned at 2 operations and budget 1 is rejected |
| Rune literals | Pass | Independent handwritten Go and generated Nim agree for ASCII, escaped byte/control, `\u`/`\U`, non-ASCII, maximum Unicode scalar, defined-type assignment, and constant arithmetic forms. Literals lower to exact integer constants rather than Nim byte-sized characters; strict work is pinned at 1 operation and budget 0 is rejected |
| `iota` constants | Pass | Independent handwritten Go and generated Nim agree for sequential values, omitted expression-list repetition, blank identifiers, shifts, multiple names, accepted defined integer types, and declaration-local reset. Go type checking resolves exact typed constants before Nim emission; strict return-only work is pinned at 1 operation with no runtime state or allocation |
| Labeled `break` / `continue` | Pass with explicit remaining boundary | Independent handwritten Go and generated Nim agree when `break Label` exits an enclosing for, fixed-array range, or expression switch and when `continue Label` advances an enclosing for/range from nested loop, switch, or range control flow. Separate break and continue targets preserve the outer `for` post exactly once. Goto and non-control labels remain rejected. Strict analysis charges each complete labeled body, pins both canonical nested-loop bounds at 61, and rejects budget 60 |
| Fixed-width integer-enum Go shape | Pass with partial upstream scope | Independent handwritten Go and generated Nim agree for OnsenTamago-shaped named `int8`/`int16`/`uint16` values, signed and unsigned boundaries, typed constants, conversions, switches, scalar-map keys, ordering, and value-receiver methods. The same-module case also gates imported enum-shaped types, constants, conversions, functions, methods, and map keys. Contract 72 remains partial because default machine-width `int`, generics, pointer methods, external modules, and its broader linked-module matrix are not all mapped |
| Integer-to-string conversion | Pass with strict dynamic rejection | Independent handwritten Go and generated Nim agree for fixed-width signed/unsigned and defined integers, ASCII/NUL, two/three/four-byte UTF-8, invalid scalar replacement, constants, and once-evaluated dynamic sources. Hosted ARC artifacts pass Valgrind/ASan/UBSan; strict profiles fold constants but reject dynamic result allocation until strings use fixed-arena storage |
| Byte-slice-to-string conversion | Pass with strict rejection | Independent handwritten Go and generated Nim agree for raw and invalid UTF-8 bytes, visible sub-slice ranges, nil/empty values, local defined source/target types, once-evaluated operands, and copy isolation after source mutation. Hosted ARC artifacts pass Valgrind/ASan/UBSan; strict profiles reject the dynamic result until strings use fixed-arena storage |
| Rune-slice-to-string conversion | Pass with strict rejection | Independent handwritten Go and generated Nim agree for valid, negative, and surrogate runes, NUL, multibyte output, visible sub-slice ranges, nil/empty values, local defined source/target types, once-evaluated operands, and mutation isolation. Hosted `GoSlice[int32]` uses explicit ownership and passes Valgrind/ASan/UBSan; strict profiles reject rune storage until dedicated element/output bounds and fixed-arena strings exist |
| Defined collection types | Pass | Local defined byte-slice and scalar-map types preserve `make`, indexing, aliasing, nil comparison/switch, comma-ok lookup, read-only range, clear, and ownership-copy lowering; handwritten Go and generated Nim match one independent oracle |
| Slice-to-array copy/view conversion | Pass | Byte slices convert to ordinary and defined fixed arrays by independent value copy or ARC-backed mutable view; zero-length nil identity and short-input failure agree in Go/Nim, value work charges the static target length, and view work is a fixed check without allocation |
| String, array, byte-slice, and map `range` | Pass | Separate handwritten-Go fixtures match generated Nim for exact UTF-8 decoding including invalid bytes, one-time evaluation, fixed-array snapshots, live slice/pointer reads, slice-header snapshots, nil/zero/no-variable loops, break/continue, and `:=`/`=` forms; strict work uses constant rune counts, exact array lengths, `maxSliceBytes`, or `maxMapEntries` |
| Value switch and fallthrough | Pass | Handwritten Go and generated Nim agree for scalar, fixed-array, nil-pointer, and reference-identity tags; one-time tag evaluation, ordered/short-circuit cases, initialized and expressionless forms, explicit break, default in the middle, lexical fallthrough, returns, and switch/loop break/continue nesting; strict builds record a conservative all-case operation bound |
| Static Go checks | Pass | `go vet ./...` completed without findings |
| Embedded target-profile E1 | Pass | Version 2 canonical/digest compatibility; version 3 exact hosted/freestanding runtime tuples; malformed/mixed-contract rejection; hosted ARC and F1 freestanding build/report integration; runtime-dependent freestanding rejection; and explicit `boundsEnforced: false` report state |
| Low-level freestanding F2a | Pass with bounded scope | A version 3 freestanding profile emits an AMD64 relocatable object for audited bool/fixed-width integer/fixed-array/value-struct logic, including fixed-width division/remainder and shifts, with external startup, `--mm:none`, no linked Nim system object, artifact-local copy/fill support, a global `Result` function, zero undefined symbols, and zero mutable data/BSS. Integer zero division and negative shift counts take deterministic trap paths; signed minimum divided by `-1`, signed arithmetic-right-shift, and counts at or above the width follow Go rather than C overflow/shift behavior. Product-neutral ABI and typed-IR artifacts record their schemas, entry, normalized types/operations, and SHA-256 digests; IR/ABI entry agreement is enforced. The named-Go-type fixture and generated-object oracle are both `191`; its version 3 IR pins 2 types, 2 functions, 76 operations, and digest `sha256:0f94170d0f03b25ea143a3df4ac3da327ec85091756c9284890cc82e40f92843`. All signed/unsigned 8/16/32/64-bit ABI mappings and deterministic IR encoding are tested. The Nim emitter remains AST-driven; dynamic storage, broader IR-driven control flow, intrinsics, aggregate layout, target linking, stack, and WCET evidence remain pending |
| Low-level freestanding F2b direct C | Pass with bounded scope | `BackendDirectC` consumes serialized version 3 IR and emits C without invoking Nim for scalar functions with local `var`/`:=` declarations, assignments, nested `if`/`else`, and one final top-level return over bool, signed/unsigned 8/16/32/64-bit, and named forms. Unsigned arithmetic produces `682`; boolean logic and signed/unsigned comparisons produce `1`; signed wrapping arithmetic, complement, negation, conversions, division/remainder, and shifts produce `97553`; local statements produce `15`; conditionals produce `177`. Signed division uses unsigned magnitudes, including exact Go results for minimum divided by `-1`; shift helpers avoid signed-left-shift overflow, implementation-defined signed right shift, and out-of-range C shift counts. Zero divisors and negative shift counts enter deterministic trap paths while handwritten Go panics. Handwritten Go, generated Nim, and IR-generated C agree for all successful results. The unsigned IR/C digests are `sha256:d319c81e4c86dc6a3b9ab4fc4526d71619c64e58cc4b7a7976afcc1aab72cf69` and `sha256:aab828f45ec741fb492cc396a9ae9d8e7a5d951bce6df112acf27fd504b35715`; boolean/comparison IR/C digests are `sha256:221744002a665e95010305c67ceb9dca3b78264aadea9201ea920da32a1ff70c` and `sha256:a51f902cd3f1cb349aa86e8b7effcedb1655056a939428abf2b71e0b0e6a691e`; signed/division/shift IR/C digests are `sha256:3f1cb516d03f7ee9a7f99eba0b9db5da367aee78179c2ad13b2658bf77ba8c9d` and `sha256:9a33bfbfe8781b529d0d48478eea1f62a0f00398425a189417a5e361af537125`; local-statement IR/C digests are `sha256:ab3398fc067b4363a5a7d67a42f7a29284c6578974552e5a67ebab9b02a5b402` and `sha256:738d858c31608ef9cb7995881d7f96fd77e4a98770a8d47e45b2fe1483051e55`; conditional IR/C digests are `sha256:b20fa6cc015e07c81d0d06c1633b927f01991d2d8604392ca977793a7c1bfd25` and `sha256:02f72c3dcf5c119adb5dfcb5f6e009274d9f9ca4affef9009a658490732971b2`. All final relocatable objects have zero undefined symbols and mutable data/BSS. `if` initializers, branch-local returns, loops, switches, parallel assignments, aggregates, intrinsics, target linking, stack, and WCET remain rejected or pending |
| KIR v1 and Direct-C++ K1 | Pass with bounded scope | Checked freestanding scalar input lowers to deterministic KIR and then independently emits Go or C++20. The five handwritten-Go fixtures and KIR-generated C++ agree at `682`, `1`, `97553`, `15`, and `177`; their KIR/C++ SHA-256 pairs are respectively `52883df2…/70400ca4…`, `470eae2b…/dc2425ac…`, `542a0bb1…/c27b4eaf…`, `dce8285c…/e871af85…`, and `c05d831f…/6a2f2df8…`. Every final C++ relocatable object has zero undefined symbols and zero mutable data/BSS. Portable `any` templates compile and execute as Go generics and native C++ templates. Parameter ownership is inferred and serialized as value/borrow/borrow-mut/consume; C++ emits `const T&`, `T&`, or callee-owned moved values while Go retains checked value semantics. The automatic-borrow case makes generated Go and generated C++ agree with separate handwritten Go at `42`. Borrowed consume, branch-joined and forwarded use after consume, borrowed rebinding, mutable-borrow temporaries, and conflicting aliases are rejection-tested. A move-only heap-owning C++ probe confirms automatic RAII destruction without user `free` and passes Valgrind, ASan, and UBSan. `kir.cpp.move` remains a Go identity fallback and native `std::move`. Standalone LSan reports the runner's `ptrace` limitation, so no LSan leak-free claim is made for the new ownership probe. Loops, switches, concrete aggregate/resource definitions, native C++ imports, specialization, target linking, stack, and WCET remain pending |
| Fixed-capacity containers E2 | Pass | Array-backed byte slices, fixed-slot scalar maps, static oversized `make` rejection, runtime boundary/exhaustion contracts, and bounded Go/Nim differential equality |
| Fixed native memory bounds E3 | Pass | Profile-sized native byte arena, global dynamic-allocation limit, live/high-water counters, deterministic byte/object exhaustion, fixed metadata slots, stale-generation rejection, one-way post-init freeze, and linked ELF `maxStaticBytes` enforcement; stack accounting begins in E4 and `boundsEnforced` stays false |
| Managed-runtime bounded-work E4 increment | Pass | Canonical/nested loop proofs, recursion rejection, same-module/imported call expansion, fixed map/slice and arena-scan charges, ownership-copy and WeakID charges, public C ABI handle-adapter bounds, entry-budget rejection, `maxOwnershipDepth`, and known compiled call-path `maxStackBytes` rejection |
| Strict-target indirect calls | Pass | Hosted noncapturing local literals lower to environment-free `nimcall`; strict target profiles reject them until indirect-call operation costs can be statically expanded, preventing an optimistic work-bound claim |
| ASan | Pass | F1 Nim freestanding, F2b direct-C, K1 Direct-C++ objects, and the KIR move-only RAII ownership probe, plus generated string, integer-string, byte/rune-slice-string, rune-literal, `iota`, labeled-break/continue, fixed-width integer-enum, fixed-array, byte-slice, and pointer-array range, scalar/array-switch, ordered-min/max, byte-slice clear/copy/append, slice-to-array copy, defined-collection, reference-switch, and bounded-map artifacts, fixed native arena, and lower-level ownership runtime |
| Standalone LSan | F2b and selected K2c–K2e workloads pass; other skips retained | The 438-input K2c else-if, K2d 788-input owned-scope / 584-input initializer, and K2e 10,504-input integer-update workloads passed targeted Go 1.23.5 LSan runs without the ptrace restriction. All five F2b direct-C fixtures have targeted pass evidence under Go 1.27.1. An intermittent silent LSan startup crash in the earlier combined runner was isolated by successful LocalStatements and Conditional reruns; no leak-free claim is made for skipped or failed workloads. |
| UBSan | Pass | F1 Nim freestanding, F2b direct-C, K1 Direct-C++ objects, and the KIR move-only RAII ownership probe, plus generated string, integer-string, byte/rune-slice-string, rune-literal, `iota`, labeled-break/continue, fixed-width integer-enum, fixed-array, byte-slice, and pointer-array range, scalar/array-switch, ordered-min/max, byte-slice clear/copy/append, slice-to-array copy, defined-collection, reference-switch, and bounded-map artifacts, fixed native arena, and lower-level ownership runtime, with recovery disabled |
| Valgrind Memcheck | Pass | F1 Nim freestanding, F2b direct-C, K1 Direct-C++ objects, the KIR move-only RAII ownership probe, fixed native arena, generated string, integer-string, byte/rune-slice-string, rune-literal, `iota`, labeled-break/continue, fixed-width integer-enum, fixed-array, byte-slice, and pointer-array range, scalar/array-switch, ordered-min/max, byte-slice clear/copy/append, slice-to-array copy, defined-collection, reference-switch, and bounded-map artifacts, ownership-runtime, generated ownership-tree, and opaque-handle workloads; no reported memory error or definite leak |

The strict runtime fixtures covering bounded containers, fixed metadata,
allocation freeze, and the native fixed arena also passed ASan, UBSan, and
Valgrind. The arena returns to zero live bytes and allocations after release;
its byte/object high-water counters remain available for evidence. Separate
tests reproduce `arenaBytes`, `maxObjects`, and post-freeze failures. The
standalone LSan artifact built successfully and was recorded as the same
environment skip under `ptrace`.

Target-profile versions 2 and 3 additionally record the final hosted ELF
writable-load byte count and segment count. A deliberately undersized
`maxStaticBytes` profile is
rejected after linking, proving that fixed metadata and generated writable
globals cannot silently sit outside the reported static RAM budget.

Strict builds also consume GCC `-fcallgraph-info=su` evidence. A deliberately
undersized `maxStackBytes` profile is rejected from the longest known compiled
call path. Public constructor, method, and release adapters are included as
stack roots. Unresolved external/runtime callees and compiled call-graph cycles
are named in the report and keep the full stack-proof flag false until the
device integration supplies their contracts; compiled-only evidence is not
presented as a complete device stack claim.

The map fixture includes read-only `range` over live and nil maps. Its checksum,
key sum, value sum, and iteration count do not depend on traversal order. Unsafe
range bodies that mutate a map or call a function capable of mutating an alias
are rejection fixtures rather than silently translated programs.

The handwritten Go and generated Nim map workload both produced the independent
oracle value `302` after adding nil-map switch equality, fixed-array map keys,
and range assignment variables. The F1 workload produced `191` from both
handwritten Go and the generated Nim relocatable object. The F2b workloads
produced unsigned `682`, boolean `1`, signed arithmetic/division/shift `97553`,
local-statement `15`, and conditional-statement `177` from handwritten Go,
generated Nim, and the
IR-generated direct-C objects. On the preceding K1 tree, Go 1.23.5 completed the
non-LSan full run for compiler, ownership, KIR, and coverage reporting in
`413.487s`, `27.341s`, `27.367s`, and `19.142s`. The coverage-instrumented
compiler, ownership, and KIR runs completed in `494.648s`, `29.225s`, and
`28.875s`; the coverage-report regression then passed in `9.143s`. After the
conditional increment, Go 1.27.1 reran the affected
F2a/F2b equality, failure, and native-safety tests, the fixed coverage-report
regression, the live OnsenTamago registry verification, and `go vet`
successfully. The dedicated F2b LSan artifacts have pass evidence for all five
fixtures under Go 1.27.1; F1 reported the `ptrace` skip. The
bounded-container, fixed-arena, and WeakID runtime LSan runs retain the same
explicit environment limitation.
The dedicated full-slice, byte-slice-literal, string-slice, string-index,
string-length, integer-string, byte/rune-slice-string, rune-literal, `iota`,
labeled-break/continue, and fixed-width integer-enum artifacts passed Valgrind,
ASan, and UBSan;
standalone LSan
reported the same `ptrace` limitation. This remains an environment skip rather
than a leak-free result.
The current differential-workload coverage is `1535/1650` source-AST
statements. ASan ran with leak detection disabled
and is not presented as substitute LSan evidence. Valgrind's independent
definite-leak gate passed.

The bounded-work fixtures also pin exact costs for imported calls, arena-backed
allocation, two-pass map insertion, map/slice ownership copies, overlap-safe
byte-slice built-in copies, WeakID registration/resolution, owned-edge
replacement, and public constructor,
method, and release adapters. Profiles below those calculated entry costs are
rejected independently of the runtime differential tests.
Bodyless foreign calls without a verified operation contract have a dedicated
strict-target rejection fixture, preventing unknown external work from being
silently treated as zero.

Run the public verification commands from the project root:

```sh
go vet ./...
go test -count=1 -timeout 30m ./...
GO_TO_NIM_SKIP_LSAN=1 go test -count=1 -timeout 30m \
  -coverpkg=./internal/compiler,./internal/ownership,./kir \
  -coverprofile=coverage.out ./internal/compiler ./internal/ownership ./kir
go run ./tools/coverage-report -implementation-profile=coverage.out
go run ./tools/coverage-report \
  -upstream-root=../onsentamago \
  -upstream-label=OnsenTamago
```

Every progress report must keep the Go syntax breadth counts above separate
from accepted-profile feature evidence, statement coverage, implementation
coverage, and fixture equality. Their denominators answer different questions.

The Go tests compile and execute the sanitizer and Valgrind variants when the
corresponding local toolchain is available. Individual skips are visible in
verbose test output and must be retained in any published verification claim.


## Owner-taking bounded snapshot factories (2026-11-05)

Stable Box, flat owning-record and bounded-owner factory arguments now compose
with checked temporary observations in mixed calls. Closed copyable generic
arguments and direct borrowed Box fields retain inferred ownership modes.
The [feature report](verification/owner-factories.md) records 1,550 handwritten
Go comparisons at each capacity 0/1/2, nine scalar families, complete event/value
strings, separate C++/scalar C ABI clients, allocation observations, 53 rejected
source flows and compiler-memory checks over 14 module graphs.

Kenbi runs before C++ compilation; compiler and generated-program memory checks
use ASan/UBSan and full Valgrind. LSan is credited only if its positive control
works. This expands eleven partial scopes; the 48-goal catalog remains
2 supported / 46 partial / 0 pending. Hosted ownership and freestanding
restrictions are unchanged.


## Native-backed factories and lazy scalar calls (2026-11-06)

Stable C++ object variables can feed direct Box, owning-record and bounded-owner
factories through lazy selections and checked observations. Native scalar calls
also compose with ternaries and short-circuit booleans while preserving inferred
borrows, mutation, consumption and static ownership joins.

The [feature report](verification/native-factories.md) records 1,550 handwritten
Go inputs at capacities 0/1/2, complete value/event strings, nine scalar payload
families, native resource and allocation/move counters, separate C++/scalar C ABI
clients, 81 source rejections and compiler-memory checks on 13 module graphs.
Kenbi precedes C++ compilation; ASan/UBSan and full Valgrind provide dynamic
evidence. LSan is credited only when its positive control works. Twelve partial
scopes expand; the fixed catalog remains 2 supported / 46 partial / 0 pending.


## Native C++ owner selection (2026-11-06)

Conditional native results transfer whole variables or construct an object from
only the selected branch. Inferred consuming parameters, same-source/nested
selections, closed generic returning calls, replacement and callback-local
owners retain branch-aware moved-state checks. Native temporary/selected
arguments in mixed/lazy calls keep their separate restrictions.

The [feature report](verification/native-selection.md) records 1,550 handwritten
Go inputs at capacities 0/1/2, complete values/event strings, exact native
creation/release/live counters, separate C++/scalar C ABI clients, 71 source
rejections and compiler-memory checks over 15 module graphs. A handwritten
native C++ baseline independently compares allocation, move and release costs.
Kenbi precedes C++ compilation; ASan/UBSan and full Valgrind supply dynamic
evidence. LSan receives credit only when its runtime control works. Twelve
partial scopes expand; the catalog remains 2 supported / 46 partial / 0 pending.


## Native rvalue call arguments (2026-11-06)

Constructed, nested and selected native objects may feed checked concrete
readonly/mutable/consuming calls directly. Owned locals retain resources through
later argument evaluation and the callee; consuming parameters move the staged
local. Ordinary alias, constness and moved-state checks remain active.

The [feature report](verification/native-arguments.md) records 1,550 handwritten
Go inputs at each capacity 0/1/2, full values/NUL/event strings, 25 exact native
constructions/releases per main call, separate clients with 26 resources, an
ordered-local native C++ allocation/move baseline, 85 source rejections and
compiler-memory checks over 15 module graphs. Kenbi precedes compilation;
ASan/UBSan and full Valgrind supply dynamic evidence. LSan receives credit only
when its positive control works. Twelve partial scopes expand; the fixed
catalog remains 2 supported / 46 partial / 0 pending.


## Independent owner arguments and Box snapshots (2026-11-06)

Concrete calls now accept independent Box, bounded and flat owning-record
constructors, factories and selected owners alongside native resources.
Materialized owner arguments survive later operands and invocation; independent
scalar observations end temporary ownership before later operands. Ordinary
alias, constness, live-reference and moved-state checks remain enforced.

The [feature report](verification/owner-temporaries.md) records 1,550 handwritten
Go inputs at each capacity 0/1/2, complete values/NUL/event strings, exact
native cleanup, separate C++/scalar C ABI clients, 15 acceptance promotions,
106 source rejections, an ordered-local C++ allocation comparison and compiler
memory checks over 28 module graphs. Kenbi precedes compilation; ASan/UBSan and
full Valgrind passed. Seven unique LSan groups were unavailable and receive no
leak-free credit. Twelve partial scopes expand; the fixed catalog remains
2 supported / 46 partial / 0 pending. No allocator or owner representation is
added.


## Temporary record field borrows (2026-11-07)

Checked calls can borrow scalar Box fields of independent temporary/selected
records, including mutable borrows. Whole-record locals retain every field
through later operands and invocation. Original source transfers, alias checks,
readonly bindings and live references remain enforced; partial consumption and
escaping field references remain rejected. No allocator or runtime wrapper is
added.

The [feature report](verification/temporary-fields.md) records 1,550 handwritten
Go inputs at each capacity 0/1/2, nine scalar payload families, complete NUL/
value/event strings, exact native cleanup, separate C++/scalar C ABI clients,
nine acceptance promotions, 141 source rejections, an ordered-local C++
allocation comparison and compiler-memory checks over 21 module graphs. Kenbi
precedes compilation; ASan/UBSan and full Valgrind passed. Seven unique LSan
groups were unavailable and receive no leak-free credit. Twelve partial scopes
expand; the fixed source catalog stays 2 supported / 46 partial / 0 pending.


## Temporary record field extraction (2026-11-07)

Scalar Box fields of independent temporary/selected records can transfer into
bindings, returns, consuming arguments, new record fields and replacements.
Call staging retains the whole temporary and moves a consuming field at final
invocation; remaining fields release automatically. Named-record partial moves,
escaping references, observed-source transfers and replacement-target conflicts
remain rejected. Generic copy fields retain their value behavior.

The [feature report](verification/field-extraction.md) records 1,550 handwritten
Go inputs at each capacity 0/1/2, nine payload families, complete values/NUL/
event strings, exact native cleanup, separate C++/scalar C ABI clients, two
acceptance promotions, 163 source rejections, an ordered-local allocation
comparison, a native generic-copy regression and compiler-memory checks over
14 graphs. Kenbi precedes compilation; ASan/UBSan and full Valgrind passed.
Eight unique LSan groups were unavailable and receive no leak-free credit.
Twelve partial scopes expand; the fixed source catalog stays
2 supported / 46 partial / 0 pending. No allocator or runtime wrapper is added.
