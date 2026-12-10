# Direct checked-frontend connection

The first executable Kinmokusei-source connection is a separate integration
module, not a change to the frontend's normal `build`/`run` commands:

```text
actual .km source
  -> existing Kinmokusei CheckFiles (parse, resolve, type-check)
  -> checked AST adapter
  -> validated KIR
     -> Go source
     -> C++20 source
```

The adapter calls neither the frontend Go generator nor the checked-Go-to-KIR
adapter. Expressions and bindings come from the checked Kinmokusei AST. Source
declaration identities resolve parameters, locals and calls; serialization uses
deterministic ordinals, not paths or offsets. Relocation/whitespace tests gate
that distinction. This is a direct connection for a small accepted shape set,
not whole-language compatibility.

## Building and using the development bridge

From this repository root, supply an explicit existing frontend checkout:

```sh
go run -buildvcs=false ./tools/kinmokusei-bridge \
  -frontend-root <path-to-frontend> -backend cpp \
  integration/kinmokusei/testdata/scalar.km > program.cpp
c++ -std=c++20 -O2 -c program.cpp -o program.o
```

`-backend kir` emits validated KIR JSON; `-backend go` emits Go source. Output
goes to stdout only after checking/lowering succeeds. `-entry` selects a
zero-argument, scalar-result function (default `result`). This default is
lowercase because `Result` is a reserved builtin type in the actual frontend.
The source boolean spelling is `boolean`. Generated Go is a `main` package of
functions by default. Add `-executable` with `-backend go` or `-backend cpp`
to emit a complete hosted program that prints the selected scalar entry result.
It still requires compilation with the target toolchain; no handwritten entry
driver is required in this mode. It is incompatible with KIR JSON output and
the launcher's test mode. C ABI entry identity is recorded in the original KIR.
See [the runnable const-arrow example](function-components.md#runnable-example).

The frontend's checked AST currently lives under `internal`. The nested module
`integration/kinmokusei` therefore uses the frontend's Go module namespace to
import the real AST/compiler packages legally. This is an explicit internal-API
development dependency, not a stable public frontend API. No source is copied,
no checker is bypassed, and neither checkout's `go.mod` is edited. The launcher
uses temporary local module replacements with network dependency lookup off.
It cleans its private module file, executable and build cache on normal success,
failure and tested cancellation. The outer `go run` command's own cache remains
the caller's responsibility; task verification supplies a disposable cache.
Builds currently recompile the bridge in that private cache. No low-latency or
production distribution claim is made for this development launcher.

## Accepted and rejected boundaries

Explicit declaration exports, named lists and empty lists connect supported
source declarations across relative modules. The frontend checks per-file
visibility; the bridge validates checked public-name/declaration mappings.
Files without export directives retain legacy import behavior. Separate public
target APIs and C ABI exports remain unconnected; see [source exports](module-exports.md).

Top-level integer/bool compile-time constants, including relative imports,
resolve to typed KIR literals without runtime global initialization. Local
shadowing and checked module identities are preserved; runtime-initialized
globals remain rejected. See [shared constants](shared-constants.md).

Enums with explicit fixed-width integer bases preserve frontend nominal checks
and lower to exact scalar values. Members, explicit conversion, switches,
integer/array ranges, aggregates, callbacks and supported generic bodies are
connected; machine-width defaults and public nominal backend APIs
remain unconnected. See [fixed-width enums](fixed-width-enums.md).

Nongeneric distinct fixed-width integer/boolean types and external direct
value-receiver methods also connect, including method recursion/chaining,
aggregate/callback arguments and results, and checked public/private visibility
across relative imports. Pointer or aggregate receivers and bound method values
remain rejected. See [scalar value methods](value-methods.md).

Generic functions support concrete specialization for the accepted value types,
with explicit/partial/inferred calls, comparable/source type-set constraints,
same-type recursion and capture-free helpers. Constraints are frontend-checked;
specialization adds no runtime dictionary or erased box. This is not an open
generic API exported by the generated module. See [generic functions](generic-functions.md).

Capture-free top-level and local const arrows are connected as ordinary KIR
functions, including expression/block bodies and scalar/array/record or void helper
results. Direct calls resolve the checked declaration identity; local helpers
are lifted with collision-free names and independent value scopes. Capture-free
function values also support callback parameters/results, anonymous invocation,
higher-order composition and mutable local arrow bindings. Initialized callback
fields and fixed-array elements support copying, replacement, range snapshots
and calls through checked paths. Nullable callbacks support explicit null guards,
installation and clearing; captures remain rejected. See [optional callbacks](optional-callbacks.md) and
[function values](function-values.md). This is function syntax, not a JSX or UI runtime.

Structural value records and transparent aliases, including generic aliases, connect named
props to those functions. Checked object literals, nested field reads/writes,
whole-field replacement, integer field updates, value copies and record/array
composition are supported. Initializers retain source evaluation order even
when field layout is canonicalized. Source comparison of object records,
nominal structs/classes, managed leaves and pointer-based write paths remain
unconnected. See [value records](value-records.md) for the exact contract and
[the component-style example](function-components.md) for both output commands.
Mixed identifier-rooted field/index paths are connected through dedicated
checked value addresses, including all integer updates and for posts; see
[value paths](value-paths.md). Writes through temporaries remain rejected.

Connected shapes are ordinary top-level functions with scalar parameters and
explicit scalar or `void` result annotations, fixed-width builtin
integer/boolean signatures, typed or supported scalar-inferred `let`/`const` locals,
ordinary identifier assignment, integer identifier compound updates and
increment/decrement, lexical blocks, `if`/`else`, scalar value
returns, bare void returns and void fallthrough, direct calls and call statements,
builtin scalar conversions, integer/boolean literals,
supported unary/binary operations, and folded constant arithmetic. Unused
locals retain their initialization and assignment effects and are explicitly
marked used in KIR for Go/warning-clean C++ emission. Call statements may discard
a scalar result or invoke a void function. Arbitrary arithmetic and conversion
expression statements remain rejected. Void is not a parameter/local value type,
and the entry still requires a scalar result.

Scalar `while` loops are connected, including nesting and body-local early
returns. Conditions are evaluated before every iteration; each body execution
has its own lexical locals. Unlabeled `break` and `continue` target the nearest
enclosing while/for/range, including through nested blocks and conditionals.
Inside switch, break instead targets the nearest switch or loop, while continue
still targets the nearest loop. Labeled jumps are not connected yet.
The KIR validator conservatively treats a while as possibly
executing zero times, so a value-result function still needs a returning continuation.
Neither loop count nor WCET is inferred or bounded by this bridge. Scalar loop
conditions/bodies cannot carry owned or generic ownership-bearing values,
including owner arguments hidden inside scalar-returning calls. Independent
resources internal to a scalar callee are not ownership carried across a loop.
Jump validation distinguishes stopping the current block from returning from
the function: mixed return/break/continue branches can terminate a loop body,
but cannot discharge the returning continuation after a possibly empty loop.
Statements after an unconditional jump (or after branches that all stop) are
rejected in the current KIR profile rather than silently discarded.

Three-clause scalar `for` loops are connected. The initializer accepts a local
`let`/`const`, identifier assignment, integer update or direct call statement;
the post accepts an identifier assignment, integer update or direct call
statement. Both scalar-result and void calls are supported in these clauses. Each
clause may be omitted. The initializer runs once in an enclosing lexical KIR
block; condition and body become a KIR while. Declaration identities preserve
body/initializer shadowing. Normal fallthrough and each continue edge targeting
this loop execute the post once; nested-loop continues, break and return do
not execute the outer post. Post statements are not appended after a body
whose branches all stop. Unreachable source remains subject to validation.

This scalar normalization adds no runtime first-iteration flag, managed
allocation or fixture-specific bound. It can duplicate the scalar post's code
at continue sites; code size/performance are not proven by result equality.
It is not an ownership cleanup rule: non-scalar/owned iteration values and
captures still need a separate backedge/lifetime model. A returning
continuation remains required for value-result functions even when a for
condition is omitted; void functions may fall through.

Value `switch` accepts fixed-width integer and boolean subjects, ordered runtime
or constant case expressions, multiple values per case, default in any position,
case-local bindings, fallthrough, break and loop-targeting continue. The subject
is evaluated once; first match wins and fallthrough bypasses the next case's
expressions. Full returning switches can satisfy a value-result function's
return requirement. Missing default or switch-local break leaves a continuation.
Type/non-scalar switches and owner-bearing case values/bodies remain rejected.
Untyped integer subjects still require an explicit fixed-width conversion.

Integer `for (const i of bound)` / `for (let i of bound)` accepts all eight
fixed-width integer bounds, including a single blank or unused binding.
The bound is snapshotted once. Mutable iteration bindings are fresh scalar
copies, so rebinding them does not alter the private counter. Negative/zero
bounds skip the body; maximum uint8/int8 bounds are tested to exhaustion and
maximum uint64 is tested with an early break. No production iteration limit is
introduced. Non-array collection/channel/iterator range, captures, labeled jumps,
named/generic and machine-width bounds remain unconnected.

The update operators are `+=`, `-=`, `*=`, `/=`, `%=`, `&=`, `|=`, `^=`,
`&^=`, `<<=`, `>>=`, `++` and `--`, for all eight fixed-width builtin integer
types. Parameters and locals resolve through their checked declaration identity.
The adapter lowers each update to one typed binary expression followed by an
assignment; existing KIR backends preserve integer wrapping and shift behavior.
This adds no managed allocation. Identifier targets and scalar elements of
identifier-based fixed arrays are connected. Indexed updates have a dedicated
KIR operation that evaluates index and RHS once, retains independent shift-count
types, and uses checked native arithmetic. Identifier-rooted record member
chains and mixed member/index paths also support integer updates. Dereference
and general addressable bases remain unconnected.

Local `const` denotes a read-only binding, not necessarily a compile-time value.
Pure integer/boolean constant initializers are folded and substituted using
checked declaration identity. Declared/inferred fixed-width types survive this
folding: unsigned complement uses the correct width, constant conversions must
be representable, and intermediate typed overflow is rejected, not wrapped.
Runtime initializers (including calls and mutable-variable reads) instead create
ordinary scalar value slots once. An alias of a runtime binding remains a value
snapshot; expressions are not substituted and re-evaluated on later reads.
Unused runtime initializers are retained. The frontend rejects writes, with an
additional read-only guard in the adapter. No new ownership runtime is involved.

Nonconstant untyped shifts such as `1 << n` now acquire a fixed-width type from
their declaration, assignment, return, conversion, function parameter, or typed
binary peer. Context propagates through unary and nested binary expressions.
Exact constant folding happens first; explicit operand types remain unchanged.
The shifted operand must fit that type before shifting, even if shifting right
would later make it fit. Shift counts keep their independent type and never
inherit the shifted value's width. The adapter rejects unresolved runtime types
before they can reach emitted code; it does not guess a target machine width.

Ordinary builtin conversions are identified by the checker's `Conversion`
flag and builtin callee identity; its optional `ConversionType` is used when
present. Arbitrary source spelling is not enough to turn a call into a cast.

Fixed arrays of the nine scalar types, including recursively nested array
elements, are connected in declarations, parameters,
results, equality, reads and simple indexed assignments. For example:

```text
function edit(a:[2]int64):[2]int64 { a[0]=9; return a; }
function result():int64 {
  let a:[2]int64=[1,2];
  let b=edit(a);
  let total:int64=0;
  for(const value of b) { total+=value; }
  return total+a[0];
}
```

The result is 12: the callee modifies its own array copy. Value range, including
`for(const [_,value] of a)`, snapshots the array and preserves fresh mutable or
const iteration values. `len`/`cap` retain Go's constant-operand versus
call-evaluation distinction. Dynamic index checks reject invalid access at
runtime; invalid constant indices are rejected during checking/lowering.
Simple `=` stores and the eleven integer compound assignments plus `++`/`--`
are connected for identifier-based arrays, including multi-level indices and
whole-subarray replacement. The same checked path supports 2D/3D scalar-leaf
updates, nested value parameters/results, independent copies and range
snapshots. Named range indices and C ABI
array layouts are not. Source declarations require an initializer; KIR-only
zero initialization is verified separately. Neither maximum accepted type
length nor bounded test input implies a target stack/copy-time guarantee.

Current rejection boundaries include Go/package imports, classes/structs/non-array collections,
nominal generic types and unspecialized generic function values,
nominal named types other than the bounded fixed-width enum/defined-scalar path,
mutable/runtime-initialized globals, source C ABI
pragmas, multiple results,
non-array collection/channel/iterator range, labeled jumps, non-call expression
statements, tasks/exceptions and
non-scalar ownership.
Machine-width/default `int` locals/signatures and dynamic shifts without any
fixed-width context are rejected. This includes a default
`const x = 1` whose resolved type is machine-width `int`; explicitly fixed-width
constants and supported inferred types such as `const x = uint8(1)` are connected.
For example, `(1 << n) == 0` and the inner shift in `1 << (1 << n)` still require
default machine-width `int` handling; a boolean result or outer shift's value
type is not a valid substitute for that missing context.
Constant shift folding
has an explicit 4096-bit shift-count bound. These are bridge limitations even
where KIR or the older Go adapter already supports more.

The bridge does not yet select strict target profiles, audit recursion/work
bounds or stack/WCET, integrate foreign resources, or connect the composed
KIR -> Go -> Nim -> C route. A runtime-free scalar object is not by itself
proof of strict embedded suitability. Existing Go-to-Nim and checked-Go-to-KIR
routes remain independent and unchanged.

## Verification

```sh
GO_TO_NIM_SKIP_LSAN=1 go run -buildvcs=false ./tools/kinmokusei-bridge \
  -frontend-root <path-to-frontend> -test
go run -buildvcs=false ./tools/kinmokusei-bridge \
  -frontend-root <path-to-frontend> -test \
  -run '^TestSourceBridge(Native|Update|Constant|Context|While|Jump|For|Call|Switch|Range|Array|ArrayUpdate|NestedArray|Arrow|Record|ValuePath|FunctionValue|CallbackStorage|FunctionNil|Generic)Differential$/LSan'
```

The nested integration module is not included by root `go test ./...`.
Its explicit gate starts from `testdata/scalar.km` and compares against
independently handwritten `testdata/oracle.go`, not frontend-generated Go.
It runs 584 inputs (73 values × eight selectors) plus an entry-function probe.
Native evidence includes i8/i32/u32 and boolean operations, scoped binding
identity, unused locals, ordinary mutation, conversion, constant folding,
bit clear, shifts, branching and direct calls. It is not an exhaustive matrix
for every mapped integer width or frontend construct.

`TestSourceBridgeUpdateDifferential` adds `testdata/updates.km` and the independent
handwritten `testdata/updates_oracle.go`: 91 values (27 explicit boundaries/counts
and 64 seeded values) × eight widths × 13 update operators = 9,464 inputs, plus
an entry probe for parameter mutation, a call on the right-hand side, self-update
and lexical shadowing. The Go oracle uses native Go compound operations through
concrete generic instantiations; it is not generated from Kinmokusei or KIR.
The comparisons retain the complete 64-bit result bit pattern, including unsigned
results converted to signed int64.

`TestSourceBridgeConstantDifferential` adds `testdata/constants.km` and handwritten
`testdata/constants_oracle.go`: 91 values × 16 paths = 1,456 inputs plus an entry
probe. It exercises all eight integer widths, boolean constants, constant aliases,
unsigned complement, runtime snapshots/calls, shadowing, inferred fixed-width
types, typed-constant dynamic shifts and wide untyped intermediate arithmetic.
The oracle uses Go `const` for pure constants and never-reassigned locals for
runtime bindings.

`TestSourceBridgeContextDifferential` adds `testdata/context.km` and handwritten
`testdata/context_oracle.go`: 83 values (19 explicit shift counts/boundaries and
64 seeded values) × eight widths × 11 contexts = 7,304 inputs plus an entry
probe. The oracle's concrete Go generic instantiations independently resolve
the nonconstant shifts. Contexts cover declarations, assignments, compound
assignments, conversions, parameters, typed peers on either side, unary
complement, comparisons, independent wide shift counts and nested return shifts.
All these fixtures undergo KIR serialization roundtrip and relocation/whitespace
identity checks. Twenty-nine boundary rejection cases and sixteen overflow
cases (also rejected by Go's type checker) pass. The latter comprise eight
typed-intermediate overflows and eight operands that cannot fit their shift
context before shifting. Structural checks ensure no untyped runtime node escapes
the adapter and all eight wide-count probes retain uint64 counts.
Structural checks distinguish folded-away pure bindings from runtime storage,
prove a call appears once, and retain unused initializers. These matrices do not
exercise the composed Nim/C route or imply general Kinmokusei completeness.

`TestSourceBridgeWhileDifferential` adds `testdata/while.km` and independently
handwritten `testdata/while_oracle.go`: 91 values × 16 paths = 1,456 inputs plus
an entry probe. Paths exercise eight integer widths, runtime const snapshots in
each iteration, zero iterations, a condition call, early returns, nested loops,
local shadowing, a boolean flag, an empty loop body, all-returning loop branches
and guarded division. Only the fixture bounds its iterations; no test-specific
loop limit is inserted into output. Go and native execution have one-minute
test timeouts; Go is built and then run directly so timeout cancellation targets
the executable rather than only a `go run` parent. This is not a production WCET
mechanism. Root KIR tests separately gate malformed loops, scope escape, missing
continuation returns, owner references and preserved pre-loop move state.

`TestSourceBridgeJumpDifferential` adds `testdata/jumps.km` and handwritten
`testdata/jumps_oracle.go`: 91 values × 16 paths = 1,456 inputs plus an entry
probe. Eight paths cover concrete integer widths; other paths cover inner-loop
break/continue targeting, nested blocks, mixed return/jump branches, condition
re-evaluation and per-iteration snapshots/shadowing. Root KIR tests additionally
check all nine pairs of return/break/continue branch endings, fourteen malformed
or misplaced jump cases, two native jump/roundtrip probes, and preservation of
pre-loop ownership state.

`TestSourceBridgeForDifferential` adds `testdata/for.km` and independently
handwritten `testdata/for_oracle.go`: **91 values × 27 paths = 2,457 inputs** plus
an entry probe. Eight paths exercise fixed-width arithmetic within for loops;
the other paths cover initializer/body shadowing, zero iterations, omitted
clauses, nested for/while targeting, all-jump branch endings, early returns,
assignment/call/shift/decrement posts, a loop-scoped constant and a boolean
post. Three paths guard a deliberately failing post behind break, return or
zero iterations. The handwritten oracle uses native Go for loops, not the
bridge's while/post rewrite. Eleven structural edge cases plus an absent-post
check preserve input trees and stop at nested-loop boundaries. Eleven source
rejections retain scope, type, const and unreachable-code checks; call-only
initializer/post cases have moved to positive coverage.

`TestSourceBridgeCallDifferential` adds `calls.km` and independent
`calls_oracle.go`: **91 values × 16 paths = 1,456 inputs** plus an entry probe.
Void recursion, bare returns/fallthrough, discarded calls over nine scalar
types and call-only for clauses are exercised. Four separate failure paths
check that body, initializer, continue-post and transitive calls retain division
by zero: Go reports the expected panic and C++ raises an arithmetic trap.
Thirteen rejection cases keep void out of value contexts and reject unsupported
expression statements. Checked function identity is preserved even when the
frontend resolves a call before a same-named local binding.

`TestSourceBridgeSwitchDifferential` and `TestSourceBridgeRangeDifferential`
each add **91 values × 20 paths = 1,820 inputs** plus an entry. The switch matrix
covers eight integer widths, boolean subjects, dynamic multi-case matching,
default/fallthrough, case scope and nested loop targeting. Deliberately failing
later case expressions must remain unevaluated after a match or fallthrough.
The range matrix covers all widths, mutable bound/iteration bindings, blank and
unused bindings, nested switch/loop jumps and maximal narrow integer bounds.
Thirteen switch and ten range negative-source cases retain the boundaries.

`TestSourceBridgeArrayDifferential` adds `arrays.km` and handwritten
`arrays_oracle.go`: **91 values × 22 paths = 2,002 inputs** plus an entry.
It covers nine element types, zero/empty values, copy isolation, arguments and
results, equality, dynamic indices, len/cap, range snapshots and composition
with loops, switch, continue and indexed for posts. Four separate failure
paths retain negative/upper-bound access errors and failing len/range operands.
Ten negative-source cases preserve unsupported/invalid-shape boundaries.

`TestSourceBridgeArrayUpdateDifferential` adds `array_updates.km` and its
handwritten Go oracle: **91 values × (eight widths × 13 operators + eight
composition paths) = 10,192 inputs**, plus an entry. Composition includes
indexed for clauses, continue/break, nested loops, array parameters/results,
same-array RHS reads, constant indices and full-width shift counts. Five failure
paths preserve bounds/division/shift errors, including a failing RHS before
invalid destination access. Eleven negative-source cases reject unsupported
types/targets and invalid constant operations.

`TestSourceBridgeNestedArrayDifferential` adds recursive arrays with
**91 values × (eight widths × 13 updates + twelve composition paths) =
10,556 inputs**, plus entry. It verifies leaf/row writes, 3D access, copy
isolation, value arguments/results, snapshot range, boolean leaves, empty
dimensions and indexed loop posts. Six additional dynamic failure paths and
nine rejected source cases retain the checked boundaries.

`TestSourceBridgeArrowDifferential` adds **1,092 inputs plus entry** for const
arrows, typed parameters/results, composition, nested helpers and shadowing.
The production CLI executable test separately checks that both output targets
compile and run without a handwritten entry driver.

`TestSourceBridgeRecordDifferential` adds **91 × 24 = 2,184 inputs plus entry**
for named/nested props, alias chains, field operations, eight-width updates,
array composition and copy isolation. Four runtime failure paths, eight current
rejected sources and relocation checks are separate. `TestRecordExecutableCLI`
executes the public named-props example through both production emitters.

`TestSourceBridgeValuePathDifferential` adds **91 × 116 = 10,556 inputs plus
entry**, covering mixed record/array writes, eight-width integer updates,
replacements, loops, copy isolation and returned-temporary reads. Eight failure
paths, seven rejected sources, relocation and the executable array-props example
are checked separately.

`TestSourceBridgeFunctionValueDifferential` adds **91 × 24 = 2,184 inputs plus
entry** for capture-free function values, callbacks, mutable slots, higher-order
composition, anonymous arrows, value signatures, recursion and all eight widths.
Four failure paths, six currently rejected sources, relocation and the public callback
example's generated Go/C++ executables are checked separately.

`TestSourceBridgeCallbackStorageDifferential` adds **91 × 24 = 2,184 inputs plus
entry** for callbacks in nested props/arrays, copying and replacement, range
snapshots, returned temporaries, higher-order fields and component arrays.
Four failure paths, eight rejected sources, relocation and the executable
callback-props example are checked separately.

`TestSourceBridgeFunctionNilDifferential` adds **91 × 20 = 1,820 inputs plus
entry** for nullable callbacks, explicit guards, installation/clearing, props,
arrays, snapshots, loops and higher-order signatures. Four failure paths,
eight rejected sources, relocation and the optional-callback CLI are separate.

`TestSourceBridgeGenericDifferential` adds **91 × 40 = 3,640 inputs plus entry**
for explicit/partial/inferred generic calls, numeric/comparable constraints,
value arrays/props, callback transforms, forwarding, recursion and isolated
local helpers. Four failure paths, fourteen rejected sources, immutable-AST
reuse/relocation and expansion-limit checks are separate. The public generic
props example runs through both CLI outputs. See [generic functions](generic-functions.md).

Generic transparent aliases add **2,912 inputs plus entry**; fixed-width integer
`min`/`max` adds **3,640 inputs plus entry**. Both have four dynamic failure
paths, relocation checks and separate native-tool gates. The typed-props CLI
example composes alias-named props, callbacks and clamping. See
[generic aliases and integer min/max](generic-aliases-minmax.md).
A separate three-path failure-only fixture verifies that runtime min/max
inside an array selector is evaluated by len, cap and index-only range.

The relative-module matrix adds **91 × 16 = 1,456 inputs plus entry**, four
failure paths, same-name dependency helpers, diamond imports, cross-module
generic/alias/callback composition, scope boundaries and relocation/reuse.
The production module example runs on both output targets. Explicit `export`
visibility now connects separately; public target library interfaces remain pending. See
[source module linkage and exports](module-exports.md).

Shared top-level scalar constants add **91 × 24 = 2,184 inputs plus entry**,
four dynamic failures, dependency/identity guards, exact typed folding and a
two-file component CLI example. See [shared constants](shared-constants.md).

Fixed-width enums add **91 × 32 = 2,912 inputs plus entry**, four dynamic
failures, nineteen rejected sources, enum/member identity guards and an imported
component CLI example. Source nominal checks precede integer representation
lowering; general nominal backend APIs remain unconnected. See
[fixed-width enums](fixed-width-enums.md).

Scalar defined types and direct value methods add **91 × 32 = 2,912 inputs plus
entry**, eight dynamic failures, twenty-one rejected sources, metadata/identity
guards and an imported component CLI example. Same-width receiver types keep
separate checked method dispatch; see [scalar value methods](value-methods.md).

Explicit exports add **91 × 32 = 2,912 inputs plus entry**, six dynamic failures,
twenty rejected sources, checked metadata/identity guards, per-file/multi-root
visibility and an exported-component CLI example on both targets.

The twenty-seven differential source fixtures total **94,611 inputs plus twenty-seven entry probes** in the
test inventory. This is not a claim that every matrix is rerun in each batch;
the run record identifies the selected tests. These are bounded test workloads,
not language completeness or production work bounds.

Go, C++ `-O0`/`-O2`, Valgrind, ASan, UBSan and standalone LSan have distinct
gates; skips and failures must remain explicit. Linux LSan uses non-PIE
instrumented executables and must first detect a deliberately leaked 32-byte
allocation (exit 23). This checks that leak detection remains active. The
instrumentation adjustment does not change normal emitted C++ or disable LSan.
See [verification-results.md](verification-results.md) for actual run results,
including the preceding PIE runtime failures and independent empty-program probe.

## Next integration milestones

The planned foreign-library notation is `import cpp`, parallel to `import go`.
It is not yet parsed as a distinct C++ import by the inspected frontend, and
this bridge rejects foreign/package imports while connecting checked relative
named source imports. Follow the
[import connection milestones](kir.md#import-connection-milestones) for checked
import identity, annotated contracts, koichiro evidence and backend-specific
linkage. Do not add source-text import detection to bypass the checked AST.
Normal library-style calls are the goal; mandatory Unsafe use-site syntax
remains undecided, and koichiro support is an integration dependency rather than
already executed verification.

Keep a source-to-executable vertical test for each added shape. Prioritize
machine-width values and multiple-result
bindings, then broader control/data shapes and the frontend CLI connection.
The current scalar for-loop normalization preserves post execution on
`continue`, including direct-call clauses; ownership-bearing values remain future work.
Establish a versioned public checked-frontend contract before treating this
internal AST dependency as a stable distribution interface. Do not wait for
every backend feature before extending source-level integration, and do not
count the legacy Go syntax percentage as Kinmokusei completeness.
