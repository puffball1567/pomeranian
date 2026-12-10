# KIR implementation boundaries

This is a shape-level inventory, not a language-completeness percentage. The
initial Kinmokusei frontend-to-KIR connection now lives in a separate integration
module, with a narrower accepted set and its own `.km` source-to-executable
tests. The table below describes the older checked-Go adapter and KIR itself;
do not transfer all its accepted shapes to the new frontend bridge. See
[kinmokusei-frontend-bridge.md](kinmokusei-frontend-bridge.md). A
lowering rule existing in KIR does not establish source-language support or
correctness for every composition of that rule. The Go-to-Nim syntax metrics
must not be presented as KIR-to-C++ coverage.

Backend implementation and user usability are separate checkpoints. A partial
row is not necessarily usable from ordinary source or through a documented
execution command. Source-to-code generation without an executable/consumer
path and constructed-KIR-only support must remain distinguishable from a
usable source feature. New increments prioritize closing those connections;
see [usable-increment acceptance](implementation-batches.md#usable-increments).

## Connected paths and evidence

Direct-C++ builds select checked Go-to-KIR preparation without generating a
discarded Nim source string. The legacy `CompileDir` and Nim C-output path
remain available. `TestSourceOutputPreservesCheckedArtifacts` compares eleven
source fixtures across both preparations; rejection and no-Nim invocation tests
are separate from language-shape support. This routing change adds no new Go
syntax family or KIR runtime type.

| Shape | Checked Go source to KIR | KIR to Go / C++ | Current evidence and remaining limits |
| --- | --- | --- | --- |
| Shared scalar constants | Direct Kinmokusei top-level integer/bool constants and checked relative imports | Eager compile-time dependency resolution to typed KIR literals; no new runtime global storage | 2,184 inputs plus entry across four files, four dynamic failures, 14 invalid sources, cycle/depth guards, relocation and CLI. Runtime/global aggregate storage and public constant APIs remain pending. |
| Relative source modules | Direct checked Kinmokusei named imports; checked-Go module linkage unconnected | One linked program with concrete functions/arrows, aliases and shared generic specializations; existing value backends | 1,456 inputs plus entry across five files, four failures, scope/root-entry boundaries, relocation/immutable reuse and production CLI. Explicit exports connect separately; runtime globals/initialization, foreign imports and public target libraries remain pending. |
| Explicit source exports | Checked declaration exports, named/empty lists and per-file visibility; legacy modules remain compatible | Validated source public-name/local-identity mappings; existing closed-program Go/C++ lowering plus checked scalar-function Go/C++ library artifacts. No inferred target public ABI | 2,912 inputs plus entry across six files, six failures, twenty rejected sources, metadata/per-file/multi-root/identity checks, exported-component CLI and separate library consumers. No default/star/aliased re-exports, source C ABI or non-scalar public library contract. |
| Structural value records and aliases | Direct Kinmokusei named/chained transparent aliases, checked object literals and identifier-rooted nested field writes; checked-Go structs unconnected | Scalar/array/record fields, native value structs, ordered construction, reads/stores, copies and calls; KIR zero/equality | 2,184 source inputs plus entry, four failures, eight currently rejected sources and executable CLI; 640 native-effect inputs plus entry. No nominal structs/classes, owned/reference fields, source record equality or external record layouts. |
| Mixed value field/index paths | Direct Kinmokusei identifier-rooted paths such as `props.rows[i].value` and `rows[i].values[j]`; checked-Go unconnected | Checked stores, all integer updates and aggregate replacement; mixed reads retain temporary lifetimes, references and selector order | 10,556 source inputs plus entry, eight failures, seven rejected sources and production CLI; 1,200 native-effect inputs plus entry and 32 pre-trap cases. Pointer roots and writes through returned temporaries remain rejected. |
| Fixed-length scalar arrays | Checked-Go unconnected; direct Kinmokusei accepts recursive arrays with nine scalar leaf types | Native value construction/copy, parameters/results, equality, multi-level checked reads/stores, subarray replacement, integer leaf updates, len/cap; KIR zero initialization | 2,002 base and 10,556 nested source inputs, each plus entry; four base and six nested failure paths; 480 base and 480 native value-array inputs, each plus entry. No owned leaves, general addressable bases or C ABI arrays. Source zero declarations remain unavailable. |
| Indexed integer updates | Direct Kinmokusei eleven compound assignments and increment/decrement on eight fixed-width array elements; checked-Go unconnected | Dedicated `array-update`, once-only index/RHS evaluation, native Go operators and checked C++ arithmetic | 10,192 source inputs plus entry and five failure paths; 1,040 stateful native inputs plus entry; thirteen pre-trap event-order comparisons at O0/O2. No slices/maps/pointers/fields or general addressable bases. |
| Array value range | Direct Kinmokusei value or blank-key/value bindings; checked-Go unconnected | Once-evaluated value snapshot, fresh iteration copies and nearest loop posts | Included in the array matrix: source mutation, mutable values, unused/blank bindings, zero length and required call evaluation. Named indices and non-array collections remain pending. |
| Integer and boolean values | Fixed-width signed/unsigned 8/16/32/64-bit and bool, including accepted named forms | Concrete scalar mappings | Five original source fixtures exercise arithmetic, comparisons, conversions, division, shifts, locals, and conditionals. Not floats, complex, or general machine-width types. |
| Local declarations and assignments | Single/multi-name and grouped `var`; identifier `:=`/`=` including simultaneous assignment, mixed new/existing bindings, repeated `=` targets, and typed scalar `_` | All RHS evaluations precede left-to-right writes; deterministic typed temporaries and explicit scalar `discard`; declaration specifications execute in order | Assignment workload: 1,296 inputs. Declaration workload: 810 inputs, including zero initialization and blanks. Handwritten Go, KIR Go/C++, and retained Go-to-Nim comparison. No multi-result calls, field/index mutation, or general addressable expressions. |
| Integer variable updates | Eleven compound assignments plus `++`/`--`, for eight fixed-width integer types and accepted named forms | Normalized typed binary expression and assignment; bit clear supported on both targets | `TestKIRScalarUpdateSourceDifferential`: 10,504 inputs (101 values × eight types × 13 operations); `TestScalarUpdateNormalization` checks 39 statement/scope/initializer equivalents. No index, field, dereference, float, string, or general machine-width target. |
| Direct function calls | Checked-Go: accepted parameter types and one result. Direct Kinmokusei: scalar parameters, scalar/void result and call statements | Direct calls, recursion, scalar-result discard and void calls | New direct-source matrix: 1,456 inputs plus entry; four failure paths preserve call evaluation. Not multiple results, closures, methods, interfaces, or general indirect calls. |
| Const-arrow definitions and direct calls | Direct Kinmokusei top-level/local capture-free arrows; checked-Go function literals unconnected | Normalized ordinary functions with value/void results and checked binding identity | 1,092 source inputs plus entry; five current negative cases and relocation checks. Named props and function values have additional matrices; no captures or JSX. |
| Capture-free function values | Direct Kinmokusei function references, callback parameters/results, anonymous arrows and mutable local slots; checked-Go adapter unconnected | Concrete higher-order function types; native Go functions and allocation-free C++ pointers with ordered calls | 2,184 source inputs plus entry, four failure paths, six current rejected sources and callback CLI; 480 native effect inputs plus entry; 1,024 hosted-body cleanup calls. No captures, generic/variadic or foreign ABI callbacks. |
| Callback fields and fixed arrays | Direct Kinmokusei initialized callback storage, copying, replacement, range snapshots and field/index calls | Native record/array function-pointer storage; recursive comparability gates | 2,184 source inputs plus entry, four failures, eight rejected sources and callback-props CLI; 640 native effect inputs plus entry, five pre-trap traces and 1,024 hosted-body cleanup calls. No captures or foreign ABI layout claim. |
| Optional callbacks | Direct Kinmokusei nullable function aliases, null guards, installation/clearing and aggregate storage | Typed nil functions/null pointers; recursive KIR zero initialization; direct/indirect concrete argument-call ordering | 1,820 source inputs plus entry, four failures, eight rejected sources and optional-callback CLI; 480 native effect inputs plus entry, ten pre-trap traces and 1,024 hosted-body cleanup calls. General nullable values, captures and foreign callback ABIs remain unconnected. |
| Hosted executable entry | Development frontend bridge `-executable`; checked-Go build path unchanged | Generated Go/C++ entry driver prints a zero-argument scalar result without mutating input KIR | Actual command output compiles/runs on both targets; bool and eight integer-width boundaries plus native safety checks. Not a void entry, source console API, freestanding console or normal frontend build/run integration. |
| Foreign C++ scalar/array/void functions | Neither source adapter connected; `import cpp` remains planned | Body-less, explicitly trusted pure/stateful nonthrowing declarations with scalar/fixed-array value parameters and scalar/array/void result; C++ typed wrappers and overload selection. Go rejects pending C ABI integration. | Pure workload: 720 inputs plus entry; stateful scalar: 1,280 plus entry; void/local call effects: 640 plus entry; nested native arrays: 480 plus entry and eighteen signature-contract compilations. Separately linked native libraries compare with handwritten Go. Hosted-only; no references, foreign owners/methods or koichiro verification claim. |
| Stateful scalar evaluation order | Neither source adapter connects foreign calls | Call-graph fixed point and left-to-right scalar argument temporaries; native short-circuit operators preserved | Nested/local/recursive helpers, binary operations, conditions/loops and discard are exercised. Ownership/generic argument trees requiring sibling sequencing are rejected, including hidden owner/type arguments. |
| Basic conditionals | Boolean condition, `if`/`else`, nesting, and `else if` chains | Recursive block emission; else-if becomes an if in the preceding false branch | `TestKIRElseIfSourceDifferential`: 438 runtime inputs, including guarded condition evaluation, assignments, early/all-path returns, and same-named locals in separate branches. |
| Lexical blocks and if initializers | Explicit blocks; identifier `:=`/`=` including simultaneous assignment, and integer-variable updates | `block` encloses initialization and conditional; native braces on both targets | Original 584-input initializer workload plus parallel-assignment initializer cases in the separate 1,296-input workload. Preserves shadowing, else visibility and restored outer bindings. No expression-statement initializer. |
| Branch-local returns | Early return followed by continuation, and nested all-returning branches; direct Kinmokusei also connects bare void return/fallthrough | Both emitters; every value-result path must return; void may fall through | `TestKIRBranchReturnSourceDifferential`: 292 runtime inputs through handwritten Go, source-lowered KIR Go, and KIR C++ at `-O0`/`-O2`. New void source/owned matrices check bare return and cleanup. Missing value returns, wrong result types, and unreachable statements are rejected. This is not full control-flow support. |
| Scalar while loops | Not connected from checked-Go `for`; connected from direct Kinmokusei `while` | Boolean condition and lexical body, native Go/C++ loops, nesting and body-local return | Direct-source 1,456-input matrix plus entry probe; root scope/return/owner boundary tests. No owned/generic ownership-bearing loop values. Requires a returning continuation; no iteration or WCET proof. |
| Three-clause scalar for | Direct Kinmokusei initializer/condition/post, including direct-call clauses; not connected from checked-Go source | Normalized scoped block/while on both targets, with post on the current loop's continue edges | 2,457 source inputs plus entry probe; omitted clauses, shadowing, nested targeting, all-jump branches and guarded failing posts. Call clauses also use the 1,456-input call matrix. No owned iteration values or guaranteed-return proof. |
| Unlabeled loop jumps | Direct Kinmokusei break/continue within while/for; not connected from checked-Go source | Native nearest-loop jumps, mixed branch termination, lexical scope; scalar for posts are sequenced before their own continue | Separate 1,456-input jump and 2,457-input for matrices; nine branch-ending pairs, fourteen invalid-jump cases, native roundtrips and outer-owner state checks. No labeled targets or ownership backedges. |
| Portable type parameters | Checked-Go generics unconnected; direct Kinmokusei explicit/partial/inferred function specializations with checked comparable/source type-set constraints | Source becomes concrete shared functions with isolated local helpers; constructed-KIR `any` still emits native Go generics/C++ templates | 3,640 source inputs plus entry, four panic/trap paths, fourteen rejected sources, immutable AST/relocation/reuse and expansion guards; generic-props CLI on both outputs. Generic aliases now connect concrete value shapes; nominal generic types, open generic library APIs, captures, owners and polymorphic recursion remain unconnected. |
| Generic transparent aliases | Direct checked Kinmokusei aliases over concrete value shapes | Structural props, fixed arrays, nullable callbacks and inference through expanded alias signatures | 2,912 source inputs plus entry, four failure paths, metadata/128-level expansion guards and typed-props CLI; no nominal/reference alias or ABI-layout claim. |
| Integer min/max | Direct checked Kinmokusei builtin calls, including exact constant folding | All eight fixed-width integer types; eager once-only ordered operands and native value temporaries | 3,640 source inputs plus entry, four failure paths, 480 native-effect inputs plus entry, six pre-trap traces and 1,024 owner-cleanup calls; no float/string/machine-width support. |
| Fixed-width source enums | Checked nominal assignment/conversion rules, members and relative imports; arrays/records/callbacks/generics | Exact fixed-width scalar representation, no runtime enum wrapper; nominal public KIR APIs remain unconnected | 2,912 source inputs plus entry, four failures, nineteen rejected sources, metadata/relocation guards and a two-target CLI example. Defined fixed-width bases and direct value methods now connect separately; default machine-width and foreign enum APIs are unconnected. |
| Defined scalars and direct value methods | Direct Kinmokusei nongeneric distinct fixed-width integer/boolean types and enum/defined-scalar value receivers | Private checked-identity helpers with by-value receivers; scalar/aggregate/callback or void results and ordinary arguments | 2,912 source inputs plus entry, eight failures, twenty-one rejections, immutable/relocated identity and CLI checks. No pointer/aggregate/generic receivers, bound method values, dynamic dispatch or public method-set ABI. |
| Scalar value switch | Direct Kinmokusei integer/bool switch; not connected from checked-Go source | Ordered subject/case evaluation, multi-case values, default, case scopes, fallthrough and nearest jump targets | 1,820 direct-source inputs plus entry; 480 separately linked stateful-C++ inputs plus entry compare state/trace/call count with handwritten Go. No type/non-scalar switch, ownership joins or labeled jumps. |
| Fixed-width integer range | Direct Kinmokusei integer `for ... of`; not checked-Go source | Bound snapshot, private counter, fresh const/mutable/blank bindings; normalization to KIR while | 1,820 source inputs plus entry; all eight widths, bound/binding reassignment, nested switch/loop jumps and narrow maximum bounds. No collections, channels, iterators, captures, named/generic or machine-width bounds. |
| Read-only / consuming parameters | Source adapters carry values, not managed ownership; direct Kinmokusei also carries scalar arrays | Generic contracts and concrete hosted scalar owners | Inference and misuse checks exist. No full source-level alias, last-use, capture, or escape analysis. |
| Mutable borrowing | Not inferred from general source mutations | Internal `T&` parameter contract and call checks | Generic probe only; concrete immutable scalar-owner parameters reject this mode. No aggregate mutation model yet. |
| Concrete owned storage | Independent C++ source frontend connects `Box<T>` and flat structural records with direct Box fields; retained Go/Kinmokusei bridges do not expose these owners | Hosted `owned:T` for the nine scalar payload types, read/mutable scalar borrows and whole-owner/record transfers | Source-to-KIR-to-C++ handwritten Go comparisons, imports, private library use, scope/early-return cleanup and memory checks are recorded in `cpp-owned-values.md` and `koichiro-compiler-verification.md`. Ordinary scalars are not boxed. No nested owner records, owner containers, mutable field projections, general native payloads or shared ownership. |
| Optional scalar references | Independent C++ source frontend connects const Ref locals, null, boxRef/refHas/refRead/refEqual and direct/imported parameters | Hosted `ref:T`, checked snapshot results, identity and lexical owner-origin protection | Handwritten Go pointers exercise presence, null reads, same/different-owner identity, copies, scopes, early returns and post-scope mutation. Returns/storage/captures, mutable/projected references, lifetime joins and native/public ABI are rejected. This is not a general raw-pointer or escaping-lifetime model. |
| Owned early returns | Independent C++ source frontend connects Box/flat-owner-record early returns; retained bridges remain unconnected | Branch-local owner return and cleanup; live-path joins | `TestOwnedBranchReturnDifferentialAndNativeSafety`: 788 runtime inputs over nine payload types and three execution paths, plus the source owner/record suites. Returning a borrowed owner and reusing an owner consumed on a continuing path remain rejected. |
| Owned lexical cleanup | Independent C++ source frontend connects scoped Box/flat-owner-record cleanup; retained bridges remain unconnected | Automatic C++ destruction at block exit and early return; outer move states propagate | `TestOwnedScopeDifferentialAndNativeSafety`: 788 inputs; three allocations per case, at most two live together, zero afterward. Source owner/record/mutable-borrow tests compose scoped cleanup with calls and transfers. Separate checks reject scope escape, consumption of borrowed owners, and reuse after a block consumes an owner. Go result equivalence does not assert deterministic Go GC timing. |
| C ABI | Scalar entry and current scalar contract | C ABI export | No raw managed owners across the ABI; no arbitrary C++ import integration. |
| Strict embedded memory | Existing scalar freestanding profile | Heap-free scalar output | Hosted owners explicitly require hosted metadata. Fixed-arena KIR owners and complete target stack/WCET proofs remain pending. |
| Other control/data features | Not connected to this KIR profile | Not represented | Non-array collection/channel/iterator range, labeled jumps, type/non-scalar switches, general aggregates, strings/non-array collections, exceptions, closures, and concurrency remain pending. Existing Go-to-Nim support is a separate path. |

The three owned-storage suites each reuse 788 input records against different
programs; that is not 2,364 distinct language features. The 292 source-return,
438 else-if, and 584 initializer inputs likewise test several shapes, not an exhaustive program
space. Chains of depths 1, 2, 8, and 32 also have exactly the same serialized
statement representation as their explicitly nested equivalents; this is a
structural test, not additional native execution coverage.

## Verification and reporting rules

For each increment, record the accepted shape, rejected adjacent shapes,
source connection, generated targets actually executed, and native-safety
results. Distinguish implementation inspection, executable tests, and planned
work. Missing tools or blocked instrumentation are not successful evidence.

The branch-return scalar fixture also builds a freestanding C++ object through
the production build path and its runtime-free symbol/state gates. Direct C
retains its own branch-return rejection. Normalizing else-if does make chains
without branch returns available to Direct C through its existing nested-if
rules; the assignment-chain adapter/emitter check records that distinction.
The new integer-update normalization also reaches Direct C where its existing
arithmetic rules apply; adapter/emitter checks cover this composition. Direct C
still rejects `&^`/`&^=`, lexical blocks and `discard`. Identifier parallel
assignment without these operations normalizes to its existing scalar rules;
this composition has adapter/emitter checks, not a new Direct-C native matrix.
The 10,504-input integer-update workload
is Go/KIR/C++ evidence, not a new full Direct-C differential matrix.

Keep measured Go-syntax, upstream-contract, workload, and implementation
coverage as separate denominators. The versioned planned-capability catalog
now supplies separate Go/C++ checklist rates in
[backend-progress.md](backend-progress.md): 40 common goals plus target-specific
extensions, with source connection and named test evidence kept explicit.
Those checklist rates are not whole-language completeness percentages and
do not reinterpret this shape inventory or workload sizes as a denominator.
See [verification-results.md](verification-results.md) for actual run results;
collecting the catalog checks references but does not rerun their tests.

## Source-scope checkpoint and remaining boundary

`if` initializers are not just another spelling of else-if. A declaration in
an initializer has a scope covering its condition and both branches, but not
following statements. It may also shadow a parameter or outer local. The
source adapter now preserves checked variable identity rather than resolving
executable references by source spelling alone.

Both emitters, type validation, return-path analysis, ownership inference and
move-state joins traverse the explicit lexical block. Tests cover reading the
outer value in `if x := x + 1; ...`, distinct initializer variables in an else-if
chain, else visibility, restored outer bindings, and KIR-local escape rejection.
Binding keys are stable under source whitespace/token-offset changes. Managed
cleanup has separate KIR-level evidence. The independent C++ source frontend
now connects Box/flat-owner-record cleanup and scalar mutable borrows; the
retained source adapter described in this section remains unconnected.
Direct C deliberately rejects the new `block` operation rather than flattening
its scope. Existing Go-to-Nim is retained independently; the planned composed
KIR -> Go -> Nim -> C route is not yet an integrated tested backend.

Next increments must extend the accepted scalar/control-flow shapes and their
source connection with independent differential evidence. Do not infer support
for all Go initializers, closures/captures, source pointers, or aggregates from
this scoped scalar increment.

The simultaneous scalar assignment checkpoint is implemented: stage all
right-hand values before changing any left-hand binding, preserve checked
identity for mixed new/existing `:=` bindings, and handle typed scalar discarded
values without dropping required evaluation. Discarded arithmetic failures have
separate Go-panic/C++-trap checks; this does not implement C++ panic recovery.
KIR `discard` accepts a concrete scalar result or void call, not a raw owner or generic
value. Ownership effects inside a scalar-returning call are still checked.
Index/field/pointer targets and multi-result calls need their own address/result models;
scalar temporaries must not be presented as solving those cases. The first while
shape rejects ownership-bearing values inside loops. Scalar break/continue flow
is connected, but extending it to owners needs ownership checks across backedges
and jump cleanup, not a one-pass reuse of the current acyclic move-state join.
