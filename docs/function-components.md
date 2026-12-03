# Function-component execution groundwork

Capture-free components and generic props can now be split across relative
source modules using named imports. `examples/components/modules/main.km`
runs on both production executable targets; see [module linkage](module-exports.md).
This uses current selectively importable declarations, not explicit `export`
visibility, captured closures or an external library ABI.

Capture-free function values, const-arrow declarations and named value-record props connect
to both Go and C++ execution. This supports the function-writing style, not JSX,
a UI renderer, React compatibility, or stateful component lifecycles.
No change to the external frontend checkout is required for this increment:
the adapter consumes its existing checked arrow, object and alias AST.

## Runnable example

`examples/components/record-props.km` defines named props and returned view
data, a top-level `Card` arrow and an `App` arrow containing a local helper:

```ts
alias Props = { value: int64, offset: int64 };
alias View = { total: int64, visible: boolean };

const Card = (props: Props): View => ({
  total: props.value * 2 + props.offset,
  visible: true
});

const App = (): int64 => {
  const measure = (view: View): int64 => {
    if (view.visible) { return view.total; }
    return 0;
  };
  return measure(Card({ offset: 2, value: 20 }));
};
```

From the project root, with an existing frontend checkout:

```sh
go run ./tools/kinmokusei-bridge -frontend-root <path-to-frontend> \
  -backend go -entry App -executable examples/components/record-props.km > program.go
go run program.go

go run ./tools/kinmokusei-bridge -frontend-root <path-to-frontend> \
  -backend cpp -entry App -executable examples/components/record-props.km > program.cpp
c++ -std=c++20 -O2 program.cpp -o program
./program
```

Both programs print `42`. The source files produced by `-executable` include
their entry driver; no handwritten test harness is needed. The flag emits
source, not a binary, and does not execute the input automatically. Without
the flag, existing KIR/Go/C++ library-source emission is unchanged.

This is the development bridge, not integration into the frontend's ordinary
build/run commands. The hosted driver prints a zero-argument scalar entry
result. It is not the proposed `kinmokusei/console` API, a freestanding console
implementation, a void program entry, or a general application lifecycle.

## Accepted semantics

- Top-level and local `const Name = (...) => expression` or typed block bodies.
- Scalar/boolean, structural records and recursive fixed-array parameters/results; ordinary void
  helper results. Checked inferred result types must fit the same KIR profile.
- Direct/indirect calls, callback parameters/results, anonymous arrows, mutable
  local function values, nested arrow declarations, checked lexical shadowing, calls
  from loops, and composition with existing functions and array operations.
- Value-copy semantics for record/array props and results; existing Go-compatible
  integer overflow, division and shift rules.
- Transparent aliases for naming props, including generic aliases and alias chains;
  nested field reads/writes, whole-field replacement and integer field updates.

Records lower to native value structs with automatic storage; this adds no
managed field allocation or user-visible release operation. Layout and literal
evaluation order are represented separately. See [value records](value-records.md)
for the KIR contract, supported update paths and remaining layout boundaries.
The earlier fixed-array example remains in `examples/components/stateless.km`.
`examples/components/array-props.km` additionally uses `props.rows[i].value`
updates inside an arrow while preserving the caller's original props. See
[mixed value paths](value-paths.md) for both executable commands and the
once-only selector/RHS evaluation contract.

The adapter lifts each accepted arrow into an ordinary KIR function. Binding
identity, not textual naming, resolves calls. Generated helper names avoid
colliding with source declarations, and relocation does not change the KIR.
Lifting introduces no function object, capture allocation or user-managed
release. Each lifted body has an independent value scope; captured values are
rejected instead of accidentally becoming snapshots or dangling references.

The executable emitters reserve their host entry names independently from
source names such as `main` and `init`. C++ call symbols are remapped through
all nested expressions and statement paths without mutating the input KIR.

## Remaining component contract

The following remain separate end-to-end increments, not implicit promises
of the working example:

1. Explicit export visibility and public library interfaces beyond the connected
   relative imports, richer views such as strings, and normal frontend build/run.
2. A checked frontend representation of component composition or JSX, if
   adopted. KIR should receive typed calls/construction, not reparse source
   markup. Rendering is a target/runtime interface with documented output
   semantics; arbitrary Go package calls need their own target support.
3. Capture environments, shared mutable captures and escape/lifetime safety
   under automatic memory management.
4. Events, state updates, lifecycle cleanup and renderer integration, with
   observable behavior tested against an independent reference.

Capture-free callback arguments, function-valued returns, mutable local arrows
and anonymous invocation are connected; `examples/components/callbacks.km`
passes `Card` to a `Render` function. See [function values](function-values.md)
for the typed function-pointer representation and its limits. Generic callable
signatures, captured locals, strings, foreign/package imports and JSX remain unconnected.
Semicolon handling remains the frontend's responsibility.

Generic functions can now compose components through concrete specialization:
`examples/components/generic-props.km` maps a component over value props with
inferred type arguments and prints `42` on both targets. Returned callbacks
have concrete signatures; this does not add polymorphic callable values.
See [source generic functions](generic-functions.md).

`examples/components/callback-props.km` also stores a transform in props and
components in a fixed array, preserving independent callback slots when props
are copied. See [callback storage](callback-storage.md) for runnable commands
and recursive initialization/comparison boundaries.

## Verification

Optional callback props also support explicit null guards, installation and
clearing on both outputs. The public `examples/components/optional-callback.km`
prints `42`; see [optional callbacks](optional-callbacks.md) for the contract
and its separate 1,820-input differential matrix.

`TestSourceBridgeArrowDifferential` compares independent handwritten Go with
checked-source KIR Go and C++ for **91 values × 12 paths = 1,092 inputs plus
entry**. The paths cover expression/block bodies, nested helpers, shadowing,
forward calls, void helpers, bools, array props/results and copy isolation,
loops, narrow wrapping arithmetic and full-width unsigned shifts. Five current
negative-source cases and relocation checks retain the rejected boundaries.

`TestExecutableCLI` builds the actual bridge command and compiles/runs its
generated Go/C++ programs; both return the expected printed `42`.
`TestExecutableEntryTypesAndIdentity` checks bool true/false and all eight
integer widths at boundary values, including signed minimum and uint64 maximum.
Nested index calls, invalid backends/modules, unchanged input KIR and the
foreign-Go C ABI boundary have separate tests.

`TestSourceBridgeRecordDifferential` adds **91 × 24 = 2,184 inputs plus entry**,
four failure paths, eight currently rejected source cases and relocation checks.
`TestRecordExecutableCLI` compiles/runs the public named-props example on both
targets. `TestRecordForeignSequencing` compares **80 × 8 = 640 inputs plus
entry**, including state, trace and call count, against separately handwritten
Go. It tests internal records composed with trusted native scalar calls, not
foreign record layouts or connected foreign source imports.

The mixed-path matrix adds 10,556 source inputs plus entry and eight runtime
failure paths. Native-effect and pre-trap matrices separately verify 1,200
inputs plus entry and 32 failure traces. `TestValuePathExecutableCLI` executes
the array-props example on both targets. See [mixed value paths](value-paths.md).

The callback matrix adds 2,184 source inputs plus entry, four failure paths,
six currently rejected cases and the public callback CLI example on both targets.
Native callback effects add 480 inputs plus entry; hosted callback bodies
are checked across 1,024 calls with automatic owner cleanup.

Actual execution and sanitizer results are recorded in
[verification results](verification-results.md#k3p-capture-free-function-values).
These tests do not establish full UI/component support or performance bounds.
